package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pursuit/pursuit/internal/domain"
	"github.com/pursuit/pursuit/internal/sqlstore"
)

// Notes files live with one provider, which the user picks: Pursuit's own
// database, or an Obsidian vault on the server's disk. A vault is the only
// copy: the row in notes points at a file and holds no text. Each application
// gets a folder, vaultHome/<company - title>, and every Markdown file in it
// is one of its notes, whoever made it.
const (
	NotesInPursuit  = "pursuit"
	NotesInObsidian = "obsidian"

	vaultHome  = "Pursuit"
	vaultTrash = ".trash" // where Obsidian itself puts deleted files
)

// NotesProviderOption is one place notes can live. Location is the vault's
// name, once this server has one.
type NotesProviderOption struct {
	Key       string `json:"key"`
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Location  string `json:"location,omitempty"`
}

type NotesProviderView struct {
	Provider string                `json:"provider"`
	Options  []NotesProviderOption `json:"options"`
}

type NotesProviderPatch struct {
	Provider string `json:"provider" enum:"pursuit,obsidian"`
}

// hasVault is whether a may use the vault. It is the operator's own disk, so
// only the owner does, never a demo or another account.
func (s *Service) hasVault(ctx context.Context, a domain.Actor) (bool, error) {
	if s.VaultDir == "" || a.Demo {
		return false, nil
	}
	owner, err := s.DB.FirstUser(ctx)
	return err == nil && owner.ID == a.UserID, err
}

// openVault opens the vault for a. Every path below goes through the root it
// returns, which refuses to leave the folder, symlinks included.
func (s *Service) openVault(ctx context.Context, a domain.Actor) (*os.Root, error) {
	ok, err := s.hasVault(ctx, a)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.FeatureUnavailable("notes in Obsidian", "not_configured", "set PURSUIT_OBSIDIAN_VAULT to the vault's folder on the computer that runs pursuit")
	}
	root, err := os.OpenRoot(s.VaultDir)
	if err != nil {
		return nil, vaultErr(err)
	}
	return root, nil
}

// vaultErr is a vault that can't be read or written right now, such as an
// unplugged drive. Notes must not look empty then.
func vaultErr(err error) error {
	return &domain.Error{Code: "notes_unavailable", Status: 503, Message: "the Obsidian vault can't be reached: " + err.Error(),
		Hint: "check that PURSUIT_OBSIDIAN_VAULT exists and pursuit may read and write it"}
}

func (s *Service) notesProvider(ctx context.Context, userID string) (string, error) {
	p, err := s.DB.NotesProvider(ctx, userID)
	if p == "" {
		p = NotesInPursuit
	}
	return p, err
}

func (s *Service) NotesProvider(ctx context.Context) (NotesProviderView, error) {
	a, err := s.actor(ctx, false)
	if err != nil {
		return NotesProviderView{}, err
	}
	p, err := s.notesProvider(ctx, a.UserID)
	if err != nil {
		return NotesProviderView{}, err
	}
	ok, err := s.hasVault(ctx, a)
	if err != nil {
		return NotesProviderView{}, err
	}
	obsidian := NotesProviderOption{Key: NotesInObsidian, Name: "Obsidian", Available: ok}
	if ok {
		obsidian.Location = filepath.Base(s.VaultDir)
	}
	return NotesProviderView{Provider: p, Options: []NotesProviderOption{{Key: NotesInPursuit, Name: "Pursuit", Available: true}, obsidian}}, nil
}

// SetNotesProvider moves every notes file to the provider and keeps new ones
// there. Leaving a vault copies the text back and leaves its files alone.
func (s *Service) SetNotesProvider(ctx context.Context, in NotesProviderPatch) (NotesProviderView, error) {
	a, err := s.actor(ctx, true)
	if err != nil {
		return NotesProviderView{}, err
	}
	if in.Provider != NotesInPursuit && in.Provider != NotesInObsidian {
		return NotesProviderView{}, domain.Validation("provider must be pursuit or obsidian")
	}
	cur, err := s.notesProvider(ctx, a.UserID)
	if err != nil || cur == in.Provider {
		if err != nil {
			return NotesProviderView{}, err
		}
		return s.NotesProvider(ctx)
	}
	root, err := s.openVault(ctx, a)
	if err != nil {
		return NotesProviderView{}, err
	}
	defer root.Close()
	err = s.DB.WithTx(ctx, func(ctx context.Context) error {
		move := s.notesToVault
		if in.Provider == NotesInPursuit {
			move = s.notesFromVault
		}
		n, err := move(ctx, a, root)
		if err != nil {
			return err
		}
		if err := s.DB.SetNotesProvider(ctx, a.UserID, in.Provider); err != nil {
			return err
		}
		return s.audit(ctx, a, "notes.provider", "user", a.UserID, "keeps notes in "+in.Provider, map[string]any{"provider": in.Provider, "moved": n})
	})
	if err != nil {
		return NotesProviderView{}, err
	}
	return s.NotesProvider(ctx)
}

func (s *Service) notesToVault(ctx context.Context, a domain.Actor, root *os.Root) (int, error) {
	notes, err := s.DB.AllNotes(ctx, a.UserID)
	if err != nil {
		return 0, err
	}
	for _, n := range notes {
		dir, err := s.noteFolder(ctx, a, root, n.ApplicationID, true)
		if err != nil {
			return 0, err
		}
		n.Name, n.Hash = vaultName(n.Name), hashText(n.Body)
		n.Path = path.Join(dir, n.Name+".md")
		// The same text already there is this note from an earlier move.
		if old, err := root.ReadFile(n.Path); err != nil || hashText(string(old)) != n.Hash || s.noteAt(ctx, a, n.Path) {
			if n.Path, err = freePath(root, dir, n.Name); err != nil {
				return 0, err
			}
			if err := createFile(ctx, root, n.Path, n.Body); err != nil {
				return 0, err
			}
		}
		n.Name = noteNameAt(n.Path)
		if err := s.DB.UpdateNote(ctx, n); err != nil {
			return 0, err
		}
	}
	return len(notes), nil
}

func (s *Service) notesFromVault(ctx context.Context, a domain.Actor, root *os.Root) (int, error) {
	folders, err := s.DB.NoteFolders(ctx, a.UserID)
	if err != nil {
		return 0, err
	}
	moved := 0
	for app := range folders {
		notes, err := s.vaultNotes(ctx, a, root, app)
		if err != nil {
			return 0, err
		}
		for _, n := range notes {
			n.Path, n.Hash = "", ""
			if err := s.DB.UpdateNote(ctx, n); err != nil {
				return 0, err
			}
			moved++
		}
	}
	return moved, nil
}

// noteAt is whether a note already points at p.
func (s *Service) noteAt(ctx context.Context, a domain.Actor, p string) bool {
	notes, err := s.DB.AllNotes(ctx, a.UserID)
	if err != nil {
		return true
	}
	for _, n := range notes {
		if strings.EqualFold(n.Path, p) {
			return true
		}
	}
	return false
}

// noteFolder is the application's folder in the vault. It is named once and
// then kept, so a new title doesn't lose the notes. Without create it is ""
// until the folder exists.
func (s *Service) noteFolder(ctx context.Context, a domain.Actor, root *os.Root, appID string, create bool) (string, error) {
	folders, err := s.DB.NoteFolders(ctx, a.UserID)
	if err != nil || folders[appID] != "" {
		return folders[appID], err
	}
	app, err := s.DB.GetApplication(ctx, a.UserID, appID)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	for _, p := range folders {
		taken[strings.ToLower(p)] = true
	}
	base := path.Join(vaultHome, vaultName(app.Company+" - "+app.Title))
	dir := base
	for i := 2; taken[strings.ToLower(dir)]; i++ {
		dir = base + " " + strconv.Itoa(i)
	}
	if !create {
		if info, err := root.Stat(dir); errors.Is(err, fs.ErrNotExist) || (err == nil && !info.IsDir()) {
			return "", nil
		} else if err != nil {
			return "", vaultErr(err)
		}
	}
	return dir, s.DB.SetNoteFolder(ctx, a.UserID, appID, dir)
}

// vaultNotes lists an application's notes as its folder has them now, and
// brings the rows in line: a new file gets a row, an edited one a new version,
// and a row whose file is gone goes too.
func (s *Service) vaultNotes(ctx context.Context, a domain.Actor, root *os.Root, appID string) ([]domain.Note, error) {
	dir, err := s.noteFolder(ctx, a, root, appID, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.DB.ListNotes(ctx, a.UserID, appID)
	if err != nil {
		return nil, err
	}
	files, err := readFolder(root, dir)
	if err != nil {
		return nil, err
	}
	var missing []domain.Note
	for _, n := range rows {
		f, ok := files[n.Path]
		if !ok {
			missing = append(missing, n)
			continue
		}
		delete(files, n.Path)
		if err := s.noteFile(ctx, n, f); err != nil {
			return nil, err
		}
	}
	for _, n := range missing {
		// Renamed in Obsidian: the same text under another name.
		to := ""
		for p, f := range files {
			if f.hash == n.Hash {
				to = p
				break
			}
		}
		if to == "" {
			if err := ignoreConflict(s.DB.DeleteNote(ctx, a.UserID, n.ID, n.Version)); err != nil {
				return nil, err
			}
			continue
		}
		f := files[to]
		delete(files, to)
		n.Path = to
		if err := s.noteFile(ctx, n, f); err != nil {
			return nil, err
		}
	}
	for p, f := range files {
		n := domain.Note{ID: s.NewID(), UserID: a.UserID, ApplicationID: appID, Name: noteNameAt(p), Version: 1, Path: p, Hash: f.hash,
			CreatedAt: f.info.ModTime().UTC(), UpdatedAt: f.info.ModTime().UTC()}
		if err := s.DB.AdoptNote(ctx, n); err != nil {
			return nil, err
		}
	}
	if rows, err = s.DB.ListNotes(ctx, a.UserID, appID); err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, n := range rows {
		f, err := readNote(root, n.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue // gone since the folder was read
		}
		if err != nil {
			return nil, vaultErr(err)
		}
		out = append(out, s.withFile(n, f))
	}
	return out, nil
}

// noteFile records on n's row what its file says now, as a new version when
// that differs from what the row last saw.
func (s *Service) noteFile(ctx context.Context, n domain.Note, f vaultFile) error {
	if name := noteNameAt(n.Path); n.Hash == f.hash && n.Name == name {
		return nil
	} else {
		n.Name = name
	}
	n.Hash, n.UpdatedAt = f.hash, f.info.ModTime().UTC()
	return ignoreConflict(s.DB.UpdateNote(ctx, n))
}

// ignoreConflict lets a row another request has just brought in line stand.
func ignoreConflict(err error) error {
	if domain.IsCode(err, "conflict") {
		return nil
	}
	return err
}

// withFile is n as a reader sees it: the file's text, and a link that opens
// it in Obsidian.
func (s *Service) withFile(n domain.Note, f vaultFile) domain.Note {
	n.Body, n.Questions = f.text, domain.ParseRoundQuestions(f.text)
	esc := func(v string) string { return strings.ReplaceAll(url.QueryEscape(v), "+", "%20") }
	n.OpenURL = "obsidian://open?vault=" + esc(filepath.Base(s.VaultDir)) + "&file=" + esc(n.Path)
	return n
}

// listNotes reads an application's notes files from where the user keeps them.
func (s *Service) listNotes(ctx context.Context, a domain.Actor, appID string) ([]domain.Note, error) {
	p, err := s.notesProvider(ctx, a.UserID)
	if err != nil {
		return nil, err
	}
	if p == NotesInPursuit {
		return s.DB.ListNotes(ctx, a.UserID, appID)
	}
	root, err := s.openVault(ctx, a)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return s.vaultNotes(ctx, a, root, appID)
}

// loadNote reads one note, from its file when a vault holds it. root is nil
// for a note Pursuit holds; the caller closes it otherwise.
func (s *Service) loadNote(ctx context.Context, a domain.Actor, id string) (domain.Note, *os.Root, error) {
	n, err := s.DB.GetNote(ctx, a.UserID, id)
	if err != nil || n.Path == "" {
		return n, nil, err
	}
	root, err := s.openVault(ctx, a)
	if err != nil {
		return n, nil, err
	}
	notes, err := s.vaultNotes(ctx, a, root, n.ApplicationID)
	if err == nil {
		for _, n := range notes {
			if n.ID == id {
				return n, root, nil
			}
		}
		err = domain.NotFound("note")
	}
	root.Close()
	return n, nil, err
}

// addVaultNote puts a new note's file in the application's folder. The row
// comes first, so a listing in between can't take the file for a new note.
func (s *Service) addVaultNote(ctx context.Context, a domain.Actor, n domain.Note) (domain.Note, error) {
	root, err := s.openVault(ctx, a)
	if err != nil {
		return n, err
	}
	defer root.Close()
	if _, err := s.vaultNotes(ctx, a, root, n.ApplicationID); err != nil {
		return n, err
	}
	dir, err := s.noteFolder(ctx, a, root, n.ApplicationID, true)
	if err != nil {
		return n, err
	}
	if n.Path, err = freePath(root, dir, vaultName(n.Name)); err != nil {
		return n, err
	}
	n.Name, n.Hash = noteNameAt(n.Path), hashText(n.Body)
	if err := s.DB.CreateNote(ctx, n); err != nil {
		return n, err
	}
	return s.withFile(n, vaultFile{text: n.Body}), createFile(ctx, root, n.Path, n.Body)
}

// saveVaultNote writes next over cur, which loadNote has just read.
func (s *Service) saveVaultNote(ctx context.Context, root *os.Root, cur, next domain.Note) (domain.Note, error) {
	next.Hash = hashText(next.Body)
	if next.Name != cur.Name {
		next.Name = vaultName(next.Name)
	}
	if next.Name != cur.Name {
		dir := path.Dir(cur.Path)
		next.Path = path.Join(dir, next.Name+".md")
		// A change of case alone finds the note's own file there.
		if !strings.EqualFold(next.Path, cur.Path) {
			var err error
			if next.Path, err = freePath(root, dir, next.Name); err != nil {
				return next, err
			}
			next.Name = noteNameAt(next.Path)
		}
	}
	if err := s.DB.UpdateNote(ctx, next); err != nil {
		return next, err
	}
	next.Version++
	next = s.withFile(next, vaultFile{text: next.Body})
	if sqlstore.IsDryRun(ctx) {
		return next, nil
	}
	if next.Body != cur.Body {
		if err := replaceFile(root, cur, next.Body, s.NewID()); err != nil {
			return next, err
		}
	}
	if next.Path != cur.Path {
		if err := root.Rename(cur.Path, next.Path); err != nil {
			return next, vaultErr(err)
		}
	}
	return next, nil
}

// trashVaultNote moves the file to the vault's trash, as Obsidian does.
func trashVaultNote(ctx context.Context, root *os.Root, n domain.Note) error {
	if sqlstore.IsDryRun(ctx) {
		return nil
	}
	if err := root.MkdirAll(vaultTrash, 0o755); err != nil {
		return vaultErr(err)
	}
	to, err := freePath(root, vaultTrash, n.Name)
	if err != nil {
		return err
	}
	if err := root.Rename(n.Path, to); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return vaultErr(err)
	}
	return nil
}

type vaultFile struct {
	text, hash string
	info       fs.FileInfo
}

func readNote(root *os.Root, p string) (vaultFile, error) {
	info, err := root.Stat(p)
	if err != nil {
		return vaultFile{}, err
	}
	b, err := root.ReadFile(p)
	return vaultFile{text: string(b), hash: hashText(string(b)), info: info}, err
}

// readFolder reads the Markdown files in dir, by path. Hidden files, folders,
// links and anything that isn't text are not notes.
func readFolder(root *os.Root, dir string) (map[string]vaultFile, error) {
	out := map[string]vaultFile{}
	if dir == "" {
		return out, nil
	}
	entries, err := fs.ReadDir(root.FS(), dir)
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, vaultErr(err)
	}
	for _, e := range entries {
		if !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		p := path.Join(dir, e.Name())
		f, err := readNote(root, p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, vaultErr(err)
		}
		if utf8.ValidString(f.text) {
			out[p] = f
		}
	}
	return out, nil
}

// freePath is dir/name.md, or "name 2.md" and so on while that is taken. The
// file system answers, so names that differ only by case count as taken
// where they do there.
func freePath(root *os.Root, dir, name string) (string, error) {
	p := path.Join(dir, name+".md")
	for i := 2; ; i++ {
		_, err := root.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			return p, nil
		}
		if err != nil {
			return "", vaultErr(err)
		}
		p = path.Join(dir, name+" "+strconv.Itoa(i)+".md")
	}
}

// createFile writes a new file and never over one that is there.
func createFile(ctx context.Context, root *os.Root, p, text string) error {
	if sqlstore.IsDryRun(ctx) {
		return nil
	}
	if err := root.MkdirAll(path.Dir(p), 0o755); err != nil {
		return vaultErr(err)
	}
	f, err := root.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return vaultErr(err)
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Close()); err != nil {
		_ = root.Remove(p)
		return vaultErr(err)
	}
	return nil
}

// replaceFile swaps in the new text whole, unless the file has changed since
// n was read. ponytail: an edit saved in Obsidian between that check and the
// rename, microseconds apart, is lost; there is no lock to share with it.
func replaceFile(root *os.Root, n domain.Note, text, id string) error {
	tmp := path.Join(path.Dir(n.Path), ".pursuit-"+id+".tmp")
	f, err := readNote(root, n.Path)
	if err != nil {
		return vaultErr(err)
	}
	if err := root.WriteFile(tmp, []byte(text), f.info.Mode().Perm()); err != nil {
		_ = root.Remove(tmp)
		return vaultErr(err)
	}
	if f, err = readNote(root, n.Path); err != nil || f.hash != n.Hash {
		_ = root.Remove(tmp)
		if err != nil {
			return vaultErr(err)
		}
		return domain.VersionConflict("note", n.Version+1)
	}
	if err := root.Rename(tmp, n.Path); err != nil {
		_ = root.Remove(tmp)
		return vaultErr(err)
	}
	return nil
}

func hashText(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// noteNameAt is the note's name: its file's, without .md.
func noteNameAt(p string) string { return strings.TrimSuffix(path.Base(p), ".md") }

// vaultName makes a file name of a note's: no separators, none of the
// characters Obsidian or Windows refuse, not hidden, and short enough for any
// file system with a number and .md after it.
func vaultName(name string) string {
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|#^[]`, r) {
			return '-'
		}
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, name)
	for len(name) > 200 {
		_, n := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-n]
	}
	if name = strings.Trim(name, ". "); name == "" {
		return "Untitled"
	}
	return name
}
