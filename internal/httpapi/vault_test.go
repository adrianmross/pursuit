package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNotesInAVault keeps notes files in an Obsidian vault: the file is the
// only copy, edits made there show up, and nothing saved there is overwritten.
func TestNotesInAVault(t *testing.T) {
	e := newEnv(t)
	ok := func(method, path string, body map[string]any, want int) map[string]any {
		t.Helper()
		code, got := e.json(t, method, path, e.token, body)
		if code != want {
			t.Fatalf("%s %s: %d %v", method, path, code, got)
		}
		return got
	}
	app := ok("POST", "/v1/applications", map[string]any{"company": "A/B: Co", "title": "Engineer", "status": "screening"}, 201)
	files := "/v1/applications/" + app["id"].(string) + "/notes/files"
	list := func() []any { t.Helper(); return ok("GET", files, nil, 200)["data"].([]any) }
	old := ok("POST", files, map[string]any{"name": "Before", "body": "# Why us?\nThe work"}, 201)

	ok("PATCH", "/v1/notes-provider", map[string]any{"provider": "obsidian"}, 403)
	vault := t.TempDir()
	e.svc.VaultDir = vault
	if v := ok("PATCH", "/v1/notes-provider", map[string]any{"provider": "obsidian"}, 200); v["provider"] != "obsidian" {
		t.Fatalf("provider: %v", v)
	}
	dir := filepath.Join(vault, "Pursuit", "A-B- Co - Engineer")
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if read("Before.md") != "# Why us?\nThe work" {
		t.Error("the note did not move to the vault")
	}
	owner, err := e.svc.DB.FirstUser(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row, err := e.svc.DB.GetNote(t.Context(), owner.ID, old["id"].(string)); err != nil || row.Body != "" {
		t.Errorf("the database kept a copy: %q %v", row.Body, err)
	}

	// An edit in Obsidian is a new version, so a save based on the old one is refused.
	note := ok("GET", "/v1/notes/"+old["id"].(string), nil, 200)
	write("Before.md", "edited in Obsidian")
	ok("PATCH", "/v1/notes/"+old["id"].(string), map[string]any{"version": note["version"], "body": "stale"}, http.StatusConflict)
	if read("Before.md") != "edited in Obsidian" {
		t.Fatal("a stale save overwrote the vault")
	}
	note = ok("GET", "/v1/notes/"+old["id"].(string), nil, 200)
	if note["body"] != "edited in Obsidian" {
		t.Errorf("body: %v", note["body"])
	}
	note = ok("PATCH", "/v1/notes/"+old["id"].(string), map[string]any{"version": note["version"], "body": "saved"}, 200)
	if read("Before.md") != "saved" || note["body"] != "saved" {
		t.Errorf("save: %v", note)
	}
	if got := ok("GET", "/v1/notes/"+old["id"].(string), nil, 200); got["version"] != note["version"] {
		t.Errorf("version after a save: %v, answered %v", got["version"], note["version"])
	}

	// Files made, renamed and deleted there.
	write("Mine.md", "from Obsidian")
	write("skip.txt", "not a note")
	if n := list(); len(n) != 2 {
		t.Fatalf("a new file: %v", n)
	}
	if err := os.Rename(filepath.Join(dir, "Before.md"), filepath.Join(dir, "After.md")); err != nil {
		t.Fatal(err)
	}
	if got := ok("GET", "/v1/notes/"+old["id"].(string), nil, 200); got["name"] != "After" {
		t.Errorf("renamed in Obsidian: %v", got)
	}
	if err := os.Remove(filepath.Join(dir, "Mine.md")); err != nil {
		t.Fatal(err)
	}
	if n := list(); len(n) != 1 {
		t.Errorf("a deleted file: %v", n)
	}

	// Names can't leave the folder or land on another note.
	for name, want := range map[string]string{"../../x": "-..-x", "a/b": "a-b", "A/B": "", "...": "Untitled"} {
		got := ok("POST", files, map[string]any{"name": name, "body": name}, 201)["name"].(string)
		if want != "" && !strings.HasPrefix(strings.ToLower(got), strings.ToLower(want)) {
			t.Errorf("%q became %q", name, got)
		}
		if read(got+".md") != name {
			t.Errorf("%q: the file holds something else", got)
		}
	}
	if n := list(); len(n) != 5 {
		t.Errorf("notes: %v", n)
	}
	if top, _ := os.ReadDir(vault); len(top) != 1 {
		t.Errorf("the vault's top: %v", top)
	}
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link.md")); err != nil {
		t.Fatal(err)
	}
	if n := list(); len(n) != 5 {
		t.Errorf("a link out of the vault is listed: %v", n)
	}

	// Renaming onto a taken name numbers it; a dry run writes nothing.
	id := "/v1/notes/" + old["id"].(string)
	if got := ok("PATCH", id, map[string]any{"name": "Untitled"}, 200); got["name"] != "Untitled 2" {
		t.Errorf("rename: %v", got["name"])
	}
	if got := ok("PATCH", id, map[string]any{"name": "untitled 2"}, 200); got["name"] != "untitled 2" {
		t.Errorf("rename by case: %v", got["name"])
	}
	ok("PATCH", id+"?dry_run=true", map[string]any{"append": "more", "name": "Dry"}, 200)
	ok("POST", files+"?dry_run=true", map[string]any{"name": "Dry"}, 200)
	if read("untitled 2.md") != "saved" || len(list()) != 5 {
		t.Error("a dry run wrote to the vault")
	}

	// Deleted here, a file goes to Obsidian's trash.
	note = ok("GET", id, nil, 200)
	if code, b, _ := e.do(t, "DELETE", id+"?version=1000", e.token, nil, nil); code != 409 {
		t.Errorf("stale delete: %d %s", code, b)
	}
	if code, b, _ := e.do(t, "DELETE", id+"?version="+strconv.Itoa(int(note["version"].(float64))), e.token, nil, nil); code != 200 {
		t.Errorf("delete: %d %s", code, b)
	}
	if b, err := os.ReadFile(filepath.Join(vault, ".trash", "untitled 2.md")); err != nil || string(b) != "saved" {
		t.Errorf("trash: %q %v", b, err)
	}

	// A vault that isn't there is an error, never an empty list.
	if err := os.Rename(vault, vault+"-gone"); err != nil {
		t.Fatal(err)
	}
	ok("GET", files, nil, 503)
	if err := os.Rename(vault+"-gone", vault); err != nil {
		t.Fatal(err)
	}
	if n := list(); len(n) != 4 {
		t.Errorf("after the vault came back: %v", n)
	}

	// Back to Pursuit with the text, and out again without doubles.
	ok("PATCH", "/v1/notes-provider", map[string]any{"provider": "pursuit"}, 200)
	e.svc.VaultDir = ""
	if n := list(); len(n) != 4 || n[0].(map[string]any)["body"] == "" {
		t.Errorf("back in Pursuit: %v", n)
	}
	e.svc.VaultDir = vault
	ok("PATCH", "/v1/notes-provider", map[string]any{"provider": "obsidian"}, 200)
	if n := list(); len(n) != 4 {
		t.Errorf("a second move doubled notes: %v", n)
	}

	// Another account never sees the vault.
	other := e.signIn(t, "other@example.com")
	if code, got := e.json(t, "PATCH", "/v1/notes-provider", other, map[string]any{"provider": "obsidian"}); code != 403 {
		t.Errorf("another account: %d %v", code, got)
	}
}
