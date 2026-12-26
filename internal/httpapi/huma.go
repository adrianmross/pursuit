package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/adrianmross/appkit/httpx"
	"github.com/adrianmross/appkit/humax"
	"github.com/adrianmross/appkit/paging"
	"github.com/danielgtaylor/huma/v2"

	"github.com/pursuit/pursuit/internal/domain"
	"github.com/pursuit/pursuit/internal/service"
	"github.com/pursuit/pursuit/internal/spec"
	"github.com/pursuit/pursuit/internal/sqlstore"
	"github.com/pursuit/pursuit/internal/version"
)

// registerAPI adds the routes described as typed Huma operations. Their
// request shapes, validation and OpenAPI entries come from the Go types;
// the rest of http.go is being moved here one resource at a time.
func (s *Server) registerAPI(mux *http.ServeMux) {
	// Document serves both kinds of route, so Huma's own /openapi.json is off.
	s.api = humax.New(mux, "Pursuit", version.Version, func(c *huma.Config) {
		c.OpenAPIPath = ""
		// The API calls an interview a round; the Go types keep the older name.
		c.Components.Schemas = huma.NewMapRegistry("#/components/schemas/", func(t reflect.Type, hint string) string {
			name := huma.DefaultSchemaNamer(t, hint)
			if strings.HasSuffix(name, "InterviewCount") {
				return strings.Replace(name, "InterviewCount", "Progress", 1)
			}
			return strings.Replace(name, "Interview", "Round", 1)
		})
		// A string that tells null from absent is, to a client, a nullable string.
		c.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[service.OptString](), reflect.TypeFor[*string]())
		// Raw JSON is any value, not the base64 text its byte slice suggests.
		c.Components.Schemas.RegisterTypeAlias(reflect.TypeFor[json.RawMessage](), reflect.TypeFor[any]())
	})
	s.registerTags()
	s.registerFields()
	s.registerWebhooks()
	s.registerStanding()
	s.registerCompanies()
	s.registerRoles()
	s.registerRounds()
	s.registerTasks()
	s.registerNotes()
	s.registerAccountReads()
	s.registerLinks()
	s.registerDocuments()
	s.registerApplications()
	s.registerPipeline()
}

// The inputs most operations share: a JSON body, a record named in the path,
// or both.
type (
	bodyIn[B any] struct {
		humax.Write
		Body B
	}
	idWrite struct {
		humax.Write
		ID string `path:"id"`
	}
	idIn struct {
		humax.Fields
		ID string `path:"id"`
	}
	idBodyIn[B any] struct {
		humax.Write
		ID   string `path:"id"`
		Body B
	}
)

// deleteIn deletes a record that carries a version: the caller names the one
// it saw, in the query or in If-Match.
// ponytail: an Idempotency-Key's hash covers the query, not If-Match, so a
// key reused with another If-Match version replays instead of conflicting.
type deleteIn struct {
	humax.Write
	ID      string `path:"id"`
	Version int    `query:"version" minimum:"1" doc:"The record's version from the latest get. Required here or in If-Match."`
	IfMatch string `header:"If-Match" doc:"The record's version, in place of the version query parameter."`
}

func (d *deleteIn) version() (int, error) {
	if d.Version > 0 {
		return d.Version, nil
	}
	raw := strings.Trim(strings.TrimSpace(d.IfMatch), `"`)
	if raw == "" {
		return 0, domain.Validation("version is required").WithHint("pass version as a query parameter or If-Match header")
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, domain.Validation("invalid version").WithHint("version is a positive integer from the latest get")
	}
	return n, nil
}

// versionedDelete registers a delete that names the version it saw.
func (s *Server) versionedDelete(op huma.Operation, del func(ctx context.Context, id string, version int) (domain.Deleted, error)) {
	op.Responses["409"] = &huma.Response{Ref: "#/components/responses/Conflict"}
	humax.Mutate(s.api, s.Svc.DB, op, nil, func(ctx context.Context, in *deleteIn) (domain.Deleted, error) {
		v, err := in.version()
		if err != nil {
			return domain.Deleted{}, err
		}
		return del(ctx, in.ID, v)
	})
}

// SliceIn is the query of a list that is loaded whole: it returns every row
// unless limit is set, and pages by offset.
type SliceIn struct {
	humax.Fields
	Limit  int    `query:"limit" minimum:"1" maximum:"200" doc:"Page size, 1 to 200. Without it the list returns every row."`
	Cursor string `query:"cursor" doc:"page.next_cursor from the previous page, unchanged."`
}

// idSliceIn lists what one record holds, such as an application's rounds.
type idSliceIn struct {
	SliceIn
	ID string `path:"id"`
}

// pageSlice is the page of rows that in asks for.
// ponytail: httpx.PageSlice's paging, repeated; move both onto one function
// in appkit's paging when another app needs it.
func pageSlice[T any](in SliceIn, rows []T, err error) (domain.Page[T], error) {
	if err != nil {
		return domain.Page[T]{}, err
	}
	offset := 0
	if in.Cursor != "" {
		c, err := paging.DecodeCursor(in.Cursor)
		if err == nil {
			err = paging.CheckCursorSort(c, "offset")
		}
		if err != nil {
			return domain.Page[T]{}, err
		}
		if offset, err = strconv.Atoi(c.ID); err != nil || offset < 0 {
			return domain.Page[T]{}, domain.Validation("invalid cursor").WithHint("pass next_cursor from the previous page unchanged")
		}
	}
	total := len(rows)
	rows = rows[min(offset, total):]
	limit := in.Limit
	if limit == 0 {
		limit = len(rows)
	}
	out := domain.Page[T]{Data: rows[:min(limit, len(rows))], Page: domain.PageMeta{Limit: limit, Total: total}}
	if out.Data == nil {
		out.Data = []T{}
	}
	if next := offset + len(out.Data); next < total {
		out.Page.HasMore = true
		out.Page.NextCursor = paging.EncodeCursor("offset", "", strconv.Itoa(next))
	}
	return out, nil
}

// SortIn is the query of a list that pages and sorts. Exported, like ListIn
// and SliceIn, so another input can embed it: Huma skips an unexported embed.
type SortIn struct {
	humax.Fields
	Limit  int    `query:"limit" minimum:"1" maximum:"200" doc:"Page size, 1 to 200. Lists that return everything by default page only when it is set."`
	Cursor string `query:"cursor" doc:"page.next_cursor from the previous page, unchanged."`
	Sort   string `query:"sort" doc:"A field name, with an optional leading - for descending."`
}

// ListIn is the query of a list that also searches.
type ListIn struct {
	SortIn
	Q string `query:"q" doc:"Text search."`
}

func (l *SortIn) query() (domain.ListQuery, error) {
	q := domain.ListQuery{Limit: l.Limit, Sort: l.Sort}
	if l.Cursor != "" {
		c, err := paging.DecodeCursor(l.Cursor)
		if err != nil {
			return q, err
		}
		q.Cursor = &c
	}
	return q, nil
}

func (l *ListIn) query() (domain.ListQuery, error) {
	q, err := l.SortIn.query()
	q.Q = l.Q
	return q, err
}

func (s *Server) registerTags() {
	humax.Get(s.api, spec.Operation("GET", "/v1/tags", "List tags", spec.Op{CLI: "pursuit tags list"}), domain.TagFields,
		func(ctx context.Context, in *ListIn) (domain.Page[domain.Tag], error) {
			q, err := in.query()
			if err != nil {
				return domain.Page[domain.Tag]{}, err
			}
			return s.Svc.ListTags(ctx, q)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/tags", "Create a tag", spec.Op{Status: 201, CLI: "pursuit tags create --name remote"}), domain.TagFields,
		func(ctx context.Context, in *struct {
			humax.Write
			Body service.TagInput
		}) (domain.Tag, error) {
			return s.Svc.CreateTag(ctx, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("DELETE", "/v1/tags/{id}", "Delete a tag", spec.Op{CLI: "pursuit tags delete TAG_ID"}), nil,
		func(ctx context.Context, in *struct {
			humax.Write
			ID string `path:"id"`
		}) (domain.Deleted, error) {
			return s.Svc.DeleteTag(ctx, in.ID)
		})
}

func (s *Server) registerFields() {
	humax.Get(s.api, spec.Operation("GET", "/v1/fields", "List custom fields", spec.Op{CLI: "pursuit fields list"}), domain.CustomFieldFields,
		func(ctx context.Context, in *ListIn) (domain.Page[domain.CustomField], error) {
			q, err := in.query()
			if err != nil {
				return domain.Page[domain.CustomField]{}, err
			}
			return s.Svc.ListFields(ctx, q)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/fields", "Create a custom field. type is text, number, or date", spec.Op{Status: 201, CLI: "pursuit fields create --name 'Salary range' --type text"}), domain.CustomFieldFields,
		func(ctx context.Context, in *bodyIn[service.FieldInput]) (domain.CustomField, error) {
			return s.Svc.CreateField(ctx, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("DELETE", "/v1/fields/{id}", "Delete a custom field", spec.Op{CLI: "pursuit fields delete FIELD_ID"}), nil,
		func(ctx context.Context, in *idWrite) (domain.Deleted, error) {
			return s.Svc.DeleteField(ctx, in.ID)
		})
}

// WebhookInput registers a webhook.
type WebhookInput struct {
	URL    string `json:"url" minLength:"1" doc:"Where each new event is posted."`
	Secret string `json:"secret" required:"false" maxLength:"200" doc:"Signs each delivery when set."`
}

func (s *Server) registerWebhooks() {
	humax.Get(s.api, spec.Operation("GET", "/v1/webhooks", "List webhooks. Without limit it returns all", spec.Op{CLI: "pursuit webhooks list"}), nil,
		func(ctx context.Context, in *SliceIn) (domain.Page[service.WebhookView], error) {
			rows, err := s.Svc.ListWebhooks(ctx)
			return pageSlice(*in, rows, err)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/webhooks", "Register a webhook. Every new event is posted to url; see Webhooks below for the payload", spec.Op{Status: 201, CLI: "pursuit webhooks add https://example.com/hook"}), nil,
		func(ctx context.Context, in *bodyIn[WebhookInput]) (service.WebhookView, error) {
			return s.Svc.CreateWebhook(ctx, in.Body.URL, in.Body.Secret)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("DELETE", "/v1/webhooks/{id}", "Delete a webhook", spec.Op{CLI: "pursuit webhooks delete WEBHOOK_ID"}), nil,
		func(ctx context.Context, in *idWrite) (domain.Deleted, error) {
			return s.Svc.DeleteWebhook(ctx, in.ID)
		})
}

// StandingInput sets a standing answer.
type StandingInput struct {
	Key    string `json:"key" minLength:"1" doc:"A word such as work_authorization or email."`
	Answer string `json:"answer" minLength:"1" maxLength:"20000"`
}

func (s *Server) registerStanding() {
	humax.Get(s.api, spec.Operation("GET", "/v1/standing", "List standing answers. Without limit it returns all", spec.Op{CLI: "pursuit standing list"}), nil,
		func(ctx context.Context, in *SliceIn) (domain.Page[sqlstore.StandingAnswer], error) {
			rows, err := s.Svc.ListStanding(ctx)
			return pageSlice(*in, rows, err)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/standing", "Set a standing answer. Profile values also load from PURSUIT_PROFILE", spec.Op{CLI: "pursuit standing set --key work_authorization --value 'US citizen'"}), nil,
		func(ctx context.Context, in *bodyIn[StandingInput]) (sqlstore.StandingAnswer, error) {
			return s.Svc.SetStanding(ctx, in.Body.Key, in.Body.Answer)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("DELETE", "/v1/standing/{key}", "Delete a standing answer. A PURSUIT_PROFILE value for the same key still applies", spec.Op{CLI: "pursuit standing delete work_authorization"}), nil,
		func(ctx context.Context, in *struct {
			humax.Write
			Key string `path:"key"`
		}) (domain.Deleted, error) {
			return s.Svc.DeleteStanding(ctx, in.Key)
		})
}

func (s *Server) registerCompanies() {
	humax.Get(s.api, spec.Operation("GET", "/v1/companies", "List companies", spec.Op{CLI: "pursuit companies list"}), domain.CompanyFields,
		func(ctx context.Context, in *ListIn) (domain.Page[domain.Company], error) {
			q, err := in.query()
			if err != nil {
				return domain.Page[domain.Company]{}, err
			}
			return s.Svc.ListCompanies(ctx, q)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/companies", "Create a company", spec.Op{Status: 201, CLI: "pursuit companies create --name Example"}), domain.CompanyFields,
		func(ctx context.Context, in *bodyIn[service.CompanyInput]) (domain.Company, error) {
			return s.Svc.CreateCompany(ctx, in.Body)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/companies/{id}", "Get a company", spec.Op{CLI: "pursuit companies get COMPANY_ID"}), domain.CompanyFields,
		func(ctx context.Context, in *idIn) (domain.Company, error) {
			return s.Svc.GetCompany(ctx, in.ID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/companies/{id}", "Update a company. body.version is required", spec.Op{CLI: "pursuit companies update COMPANY_ID --website https://example.com"}), domain.CompanyFields,
		func(ctx context.Context, in *idBodyIn[service.CompanyPatch]) (domain.Company, error) {
			return s.Svc.UpdateCompany(ctx, in.ID, in.Body)
		})
	s.versionedDelete(spec.Operation("DELETE", "/v1/companies/{id}", "Delete a company", spec.Op{CLI: "pursuit companies delete COMPANY_ID"}), s.Svc.DeleteCompany)
}

func (s *Server) registerRoles() {
	humax.Get(s.api, spec.Operation("GET", "/v1/roles", "List roles", spec.Op{CLI: "pursuit roles list --company Example"}), domain.RoleFields,
		func(ctx context.Context, in *struct {
			ListIn
			Company   string `query:"company" doc:"Company name."`
			CompanyID string `query:"company_id"`
			Fit       string `query:"fit"`
			Source    string `query:"source"`
		}) (domain.Page[domain.Role], error) {
			q, err := in.query()
			if err != nil {
				return domain.Page[domain.Role]{}, err
			}
			q.Company, q.CompanyID, q.Fit, q.Source = in.Company, in.CompanyID, in.Fit, in.Source
			return s.Svc.ListRoles(ctx, q)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/roles", "Create a role", spec.Op{Status: 201, CLI: "pursuit roles create --company Example --title Engineer"}), domain.RoleFields,
		func(ctx context.Context, in *bodyIn[service.RoleInput]) (domain.Role, error) {
			return s.Svc.CreateRole(ctx, in.Body)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/roles/{id}", "Get a role", spec.Op{CLI: "pursuit roles get ROLE_ID"}), domain.RoleFields,
		func(ctx context.Context, in *idIn) (domain.Role, error) {
			return s.Svc.GetRole(ctx, in.ID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/roles/{id}", "Update a role. body.version is required", spec.Op{CLI: "pursuit roles update ROLE_ID --salary '$150k'"}), domain.RoleFields,
		func(ctx context.Context, in *idBodyIn[service.RolePatch]) (domain.Role, error) {
			return s.Svc.UpdateRole(ctx, in.ID, in.Body)
		})
	s.versionedDelete(spec.Operation("DELETE", "/v1/roles/{id}", "Delete a role", spec.Op{CLI: "pursuit roles delete ROLE_ID"}), s.Svc.DeleteRole)
}

func (s *Server) registerRounds() {
	// /interviews is the older name of /rounds: the same operations, kept out
	// of the reference.
	for _, old := range []bool{false, true} {
		list, one := "/v1/applications/{id}/rounds", "/v1/rounds/{id}"
		op := func(method, path, text, alias string, o spec.Op) huma.Operation {
			if !old {
				return spec.Operation(method, path, text, o)
			}
			title, _, _ := strings.Cut(text, ".")
			d := spec.Operation(method, strings.Replace(path, "/rounds", "/interviews", 1), title+". Deprecated alias of "+method+" "+path, spec.Op{Status: o.Status, ID: alias})
			d.Deprecated, d.Extensions = true, map[string]any{"x-internal": true}
			return d
		}
		humax.Get(s.api, op("GET", list, "List rounds. Without limit it returns all", "listInterviews", spec.Op{CLI: "pursuit rounds list APP_ID"}), domain.InterviewFields,
			func(ctx context.Context, in *idSliceIn) (domain.Page[domain.Interview], error) {
				rows, err := s.Svc.ListInterviews(ctx, in.ID)
				return pageSlice(in.SliceIn, rows, err)
			})
		humax.Mutate(s.api, s.Svc.DB, op("POST", list, "Add a round. stage is prepared, applied, screening, interviewing, or final (an offer has no rounds) and defaults to the current stage, or final from an offer. notes is the round's markdown document; prep is written as its ## Prep section", "addInterview", spec.Op{Status: 201, CLI: "pursuit rounds add APP_ID --kind 'System design' --when 2026-11-05"}), domain.InterviewFields,
			func(ctx context.Context, in *idBodyIn[service.InterviewInput]) (domain.Interview, error) {
				return s.Svc.AddInterview(ctx, in.ID, in.Body)
			})
		humax.Get(s.api, op("GET", one, "Get a round. notes is one markdown document (prep, transcript, questions). questions [{prompt, answer}] is parsed from it: a heading ending in ? is a question, the text under it until the next heading is the answer", "getInterview", spec.Op{}), domain.InterviewFields,
			func(ctx context.Context, in *idIn) (domain.Interview, error) {
				return s.Svc.GetInterview(ctx, in.ID)
			})
		humax.Mutate(s.api, s.Svc.DB, op("PATCH", one, "Update a round. notes replaces the whole document and requires body.version. These edit part of it and take version only as an optional check, applied in this order: prep sets the ## Prep section; set_question {prompt, answer} replaces that question's answer or adds it under ## Questions (a missing ? is added); append adds text at the end of the document, under a new ## Notes heading when it would otherwise extend the last question's answer. in_notes false folds the round to one line in the application's notes outline. done true/false marks it done", "updateInterview", spec.Op{CLI: "pursuit rounds done ROUND_ID --notes 'Went well'"}), domain.InterviewFields,
			func(ctx context.Context, in *idBodyIn[service.InterviewPatch]) (domain.Interview, error) {
				return s.Svc.UpdateInterview(ctx, in.ID, in.Body)
			})
		s.versionedDelete(op("DELETE", one, "Delete a round", "deleteInterview", spec.Op{CLI: "pursuit rounds delete ROUND_ID"}), s.Svc.DeleteInterview)
	}
}

func (s *Server) registerTasks() {
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/tasks", "List tasks. An application's to-dos, the things waiting on you. without limit it returns all", spec.Op{CLI: "pursuit tasks list APP_ID"}), domain.TaskFields,
		func(ctx context.Context, in *idSliceIn) (domain.Page[domain.Task], error) {
			rows, err := s.Svc.ListTasks(ctx, in.ID)
			return pageSlice(in.SliceIn, rows, err)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/tasks", "Add a task. title is required. stage is anytime (no stage), to_apply, prepared, applied, screening, interviewing, final, or offer and defaults to the current stage. round_id puts it on one round, which sets its stage. due_at is RFC3339 or YYYY-MM-DD", spec.Op{Status: 201, CLI: "pursuit tasks add APP_ID --title 'Send references' --due 2026-11-05"}), domain.TaskFields,
		func(ctx context.Context, in *idBodyIn[service.TaskInput]) (domain.Task, error) {
			return s.Svc.AddTask(ctx, in.ID, in.Body)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/tasks/{id}", "Get a task", spec.Op{}), domain.TaskFields,
		func(ctx context.Context, in *idIn) (domain.Task, error) {
			return s.Svc.GetTask(ctx, in.ID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/tasks/{id}", "Update a task. body.version is required. done true or false marks it done", spec.Op{CLI: "pursuit tasks done TASK_ID"}), domain.TaskFields,
		func(ctx context.Context, in *idBodyIn[service.TaskPatch]) (domain.Task, error) {
			return s.Svc.UpdateTask(ctx, in.ID, in.Body)
		})
	s.versionedDelete(spec.Operation("DELETE", "/v1/tasks/{id}", "Delete a task", spec.Op{CLI: "pursuit tasks delete TASK_ID"}), s.Svc.DeleteTask)
}

func (s *Server) registerNotes() {
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/notes", "The application's compiled notes as one markdown document: its own notes, then each round with in_notes true under a ## Kind · Stage · date heading (the round's headings move one level down). Returns {application_id, markdown, rounds, left_out}", spec.Op{CLI: "pursuit apps notes APP_ID"}), nil,
		func(ctx context.Context, in *idIn) (map[string]any, error) {
			return s.Svc.CompiledNotes(ctx, in.ID)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/notes/files", "List an application's notes files: markdown files of their own beside its notes and its rounds' notes. Each returns questions parsed like a round's", spec.Op{}), domain.NoteFields,
		func(ctx context.Context, in *idSliceIn) (domain.Page[domain.Note], error) {
			rows, err := s.Svc.ListNotes(ctx, in.ID)
			return pageSlice(in.SliceIn, rows, err)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/notes/files", "Add a notes file. name is required; body is markdown", spec.Op{Status: 201}), domain.NoteFields,
		func(ctx context.Context, in *idBodyIn[service.NoteInput]) (domain.Note, error) {
			return s.Svc.AddNote(ctx, in.ID, in.Body)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/notes/{id}", "Get a notes file", spec.Op{}), domain.NoteFields,
		func(ctx context.Context, in *idIn) (domain.Note, error) {
			return s.Svc.GetNote(ctx, in.ID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/notes/{id}", "Update a notes file. body replaces it and requires body.version; set_question {prompt, answer} and append edit part of it without one, as on a round; name renames it", spec.Op{}), domain.NoteFields,
		func(ctx context.Context, in *idBodyIn[service.NotePatch]) (domain.Note, error) {
			return s.Svc.UpdateNote(ctx, in.ID, in.Body)
		})
	s.versionedDelete(spec.Operation("DELETE", "/v1/notes/{id}", "Delete a notes file; version query or If-Match", spec.Op{}), s.Svc.DeleteNote)
	humax.Get(s.api, spec.Operation("GET", "/v1/notes-provider", "Where you keep notes files: provider is pursuit or obsidian, and options says which this server can use", spec.Op{CLI: "pursuit notes provider"}), nil,
		func(ctx context.Context, _ *humax.Fields) (service.NotesProviderView, error) {
			return s.Svc.NotesProvider(ctx)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/notes-provider", "Pick where you keep notes files. body {provider}. Every notes file moves there, and that app then holds the only copy. obsidian needs a vault on this server (PURSUIT_OBSIDIAN_VAULT)", spec.Op{CLI: "pursuit notes provider obsidian"}), nil,
		func(ctx context.Context, in *bodyIn[service.NotesProviderPatch]) (service.NotesProviderView, error) {
			return s.Svc.SetNotesProvider(ctx, in.Body)
		})
}

// A list answered whole under "data", with no page.
type (
	FeatureList struct {
		Data []service.FeatureView `json:"data"`
	}
	MatchList struct {
		Data []service.Match `json:"data"`
	}
	Caps struct {
		Data []sqlstore.CompanyCap `json:"data"`
	}
)

// registerAccountReads adds what describes the signed-in user: features,
// plan, profile, caps, and the two searches over their own writing.
func (s *Server) registerAccountReads() {
	humax.Get(s.api, spec.Operation("GET", "/v1/features", "Every feature with configured (this server is set up for it), entitled (your plan includes it, always true without billing), enabled (your on/off; experimental ones start off) and available (all three)", spec.Op{}), nil,
		func(ctx context.Context, _ *humax.Fields) (FeatureList, error) {
			out, err := s.Svc.ListFeatures(ctx)
			return FeatureList{out}, err
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/features/{id}", "Turn a feature on or off for yourself. body {enabled}. an endpoint behind a feature answers 403 feature_unavailable with details.reason not_configured, not_entitled or disabled", spec.Op{}), nil,
		func(ctx context.Context, in *idBodyIn[service.FeaturePatch]) (service.FeatureView, error) {
			return s.Svc.SetFeature(ctx, in.ID, in.Body)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/billing", "Your plan: enabled (this server sells plans), status (Stripe subscription status or none), active, current_period_end, cancel_at_period_end, entitlements", spec.Op{}), nil,
		func(ctx context.Context, _ *humax.Fields) (service.BillingView, error) {
			return s.Svc.Billing(ctx)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/profile", "Get the applicant profile. Standing answers as a map, for the browser extension", spec.Op{}), nil,
		func(ctx context.Context, _ *humax.Fields) (service.ProfileView, error) {
			return s.Svc.ApplicantProfile(ctx)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/caps", "List company caps. Per-company application limits", spec.Op{CLI: "pursuit caps"}), nil,
		func(ctx context.Context, _ *humax.Fields) (Caps, error) {
			rows, err := s.Svc.ListCaps(ctx)
			return Caps{rows}, err
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/questions", "The question bank: every question in every round's notes, newest round first, with round_id, application_id, company, title, stage and kind. q filters prompt, answer, company and title; limit, cursor, fields", spec.Op{CLI: "pursuit questions list --q migration"}), domain.BankQuestionFields,
		func(ctx context.Context, in *struct {
			SliceIn
			Q string `query:"q" doc:"Filters prompt, answer, company and title."`
		}) (domain.Page[domain.BankQuestion], error) {
			rows, err := s.Svc.ListRoundQuestions(ctx, in.Q)
			return pageSlice(in.SliceIn, rows, err)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/answers/similar", "Smart search: saved answers, interview rounds' prep and notes, and text documents close in meaning to q, best first. [{source (answer, round, document), source_id, title, snippet, score 0-1, link, answer}]. limit (default 10, max 50). needs the smart_search feature: 403 feature_unavailable otherwise", spec.Op{}), nil,
		func(ctx context.Context, in *struct {
			humax.Fields
			Q     string `query:"q" doc:"The text to search by meaning."`
			Limit int    `query:"limit" minimum:"1" doc:"How many matches, 10 by default and 50 at most."`
		}) (MatchList, error) {
			out, err := s.Svc.Similar(ctx, in.Q, in.Limit)
			return MatchList{out}, err
		})
}

// SweepInput names who runs a check of every posting.
type SweepInput struct {
	Owner string `json:"owner" required:"false" doc:"Who holds the sweep; your token's name by default."`
}

func (s *Server) registerLinks() {
	humax.Get(s.api, spec.Operation("GET", "/v1/links", "List postings. Every checked posting. attention=true returns closed or changed ones and cannot be combined with status or changed", spec.Op{CLI: "pursuit links --fields company,title,status,detail"}), domain.LinkFields,
		func(ctx context.Context, in *struct {
			SortIn
			// The three filters stay text so they read as before: any case, and
			// the boolean spellings httpx.BoolParam takes.
			Status    string `query:"status" doc:"live, closed, or unknown."`
			Changed   string `query:"changed" doc:"true or false: only postings whose page changed, or did not."`
			Attention string `query:"attention" doc:"true returns only closed or changed postings."`
		}) (domain.Page[domain.LinkHealth], error) {
			none := domain.Page[domain.LinkHealth]{}
			lq, err := in.query()
			if err != nil {
				return none, err
			}
			switch status := strings.ToLower(strings.TrimSpace(in.Status)); status {
			case "", domain.LinkLive, domain.LinkClosed, domain.LinkUnknown:
				lq.LinkStatus = status
			default:
				return none, domain.Validation("invalid link status %q", in.Status).WithHint("status is live, closed, or unknown")
			}
			if lq.Attention, err = httpx.BoolParam(in.Attention, "attention"); err != nil {
				return none, err
			}
			if in.Changed != "" {
				v, err := httpx.BoolParam(in.Changed, "changed")
				if err != nil {
					return none, err
				}
				lq.Changed = &v
			}
			if lq.Attention && (lq.LinkStatus != "" || lq.Changed != nil) {
				return none, domain.Validation("attention cannot be combined with status or changed").WithHint("pass attention=true, or filter by status and changed")
			}
			return s.Svc.ListLinks(ctx, lq)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/links/check", "Check all postings. Sweeps every posting. one replica holds the advisory lock", spec.Op{CLI: "pursuit check-links --all"}), nil,
		func(ctx context.Context, in *struct {
			humax.Write
			Body *SweepInput
		}) (service.CheckReport, error) {
			owner := ""
			if in.Body != nil {
				owner = in.Body.Owner
			}
			if a, ok := domain.ActorFrom(ctx); ok && owner == "" {
				owner = a.Name
			}
			return s.Svc.SweepOnce(ctx, owner)
		})
}

// DocumentFile and ArtifactFile are a stored file with its body; a binary
// body is base64.
type (
	DocumentFile struct {
		ID          string `json:"id"`
		Kind        string `json:"kind"`
		Filename    string `json:"filename"`
		Label       string `json:"label"`
		Primary     bool   `json:"primary"`
		ContentType string `json:"content_type"`
		Body        string `json:"body"`
		CreatedAt   string `json:"created_at"`
	}
	ArtifactFile struct {
		ID            string `json:"id"`
		ApplicationID string `json:"application_id"`
		Kind          string `json:"kind"`
		Filename      string `json:"filename"`
		ContentType   string `json:"content_type"`
		Body          string `json:"body"`
		CreatedAt     string `json:"created_at"`
	}
)

// registerDocuments adds the JSON routes of documents and artifacts. The
// uploads stay plain handlers: they also take multipart.
func (s *Server) registerDocuments() {
	humax.Get(s.api, spec.Operation("GET", "/v1/documents", "List user documents: base_resume, cover_letter, other. limit, cursor; no limit returns all", spec.Op{CLI: "pursuit documents list"}), nil,
		func(ctx context.Context, in *SliceIn) (domain.Page[service.DocumentView], error) {
			rows, err := s.Svc.ListDocuments(ctx)
			return pageSlice(*in, rows, err)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/documents/{id}", "Document with body, label and primary; binary bodies are base64", spec.Op{CLI: "pursuit documents get DOCUMENT_ID"}), nil,
		func(ctx context.Context, in *idIn) (DocumentFile, error) {
			d, err := s.Svc.GetDocument(ctx, in.ID)
			return DocumentFile{d.ID, d.Kind, d.Filename, d.Label, d.Primary, d.ContentType, d.Body, d.CreatedAt}, err
		})
	// A body replaces a text document's content, so this takes what an upload does.
	patch := spec.Operation("PATCH", "/v1/documents/{id}", "Body {label?, primary?, body?}. primary: true makes it the main one of its kind. body replaces a text document's content (a cover letter written in place)", spec.Op{})
	patch.MaxBodyBytes = 10 << 20
	humax.Mutate(s.api, s.Svc.DB, patch, nil,
		func(ctx context.Context, in *idBodyIn[service.DocumentPatch]) (service.DocumentView, error) {
			return s.Svc.UpdateDocument(ctx, in.ID, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("DELETE", "/v1/documents/{id}", "Delete a document", spec.Op{CLI: "pursuit documents delete DOCUMENT_ID"}), nil,
		func(ctx context.Context, in *idWrite) (domain.Deleted, error) {
			return s.Svc.DeleteDocument(ctx, in.ID)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/artifacts/{id}", "Get an artifact. Includes the body", spec.Op{CLI: "pursuit artifacts get ARTIFACT_ID"}), nil,
		func(ctx context.Context, in *idIn) (ArtifactFile, error) {
			a, err := s.Svc.GetArtifact(ctx, in.ID)
			return ArtifactFile{a.ID, a.ApplicationID, a.Kind, a.Filename, a.ContentType, a.Body, a.CreatedAt}, err
		})
}

// appsIn is the query of the applications list.
type appsIn struct {
	ListIn
	// Repeated or comma-separated, so both are read: explode gives every
	// value, and the handler splits each on commas.
	Status    []string `query:"status,explode" doc:"Only these statuses; repeat it or separate them with commas."`
	StatusNot []string `query:"status_not,explode" doc:"Leave these statuses out; repeat it or separate them with commas."`
	Company   string   `query:"company" doc:"Company name."`
	CompanyID string   `query:"company_id"`
	Fit       string   `query:"fit"`
	Source    string   `query:"source"`
	Tag       string   `query:"tag" doc:"A tag's name."`
	Stale     string   `query:"stale" doc:"true lists applications with no recent activity."`
	Archived  string   `query:"archived" doc:"true lists archived applications instead of current ones."`
}

func (in *appsIn) query() (domain.ListQuery, error) {
	q, err := in.ListIn.query()
	if err != nil {
		return q, err
	}
	q.Company, q.CompanyID, q.Fit, q.Source, q.Tag = in.Company, in.CompanyID, in.Fit, in.Source, in.Tag
	for dst, raws := range map[*[]string][]string{&q.Status: in.Status, &q.StatusExclude: in.StatusNot} {
		for _, part := range strings.Split(strings.Join(raws, ","), ",") {
			if part = strings.TrimSpace(part); part == "" {
				continue
			}
			st, err := domain.ParseStatus(part)
			if err != nil {
				return q, err
			}
			*dst = append(*dst, st)
		}
	}
	for name, f := range map[string]struct {
		raw string
		dst *bool
	}{"stale": {in.Stale, &q.Stale}, "archived": {in.Archived, &q.Archived}} {
		switch strings.ToLower(f.raw) {
		case "", "0", "false":
		case "1", "true":
			*f.dst = true
		default:
			return q, domain.Validation("invalid " + name).WithHint(name + " is true or false")
		}
	}
	return q, nil
}

// VersionInput names the version of the record a write was based on.
type VersionInput struct {
	Version int `json:"version" minimum:"1" doc:"The application's version from the latest get."`
}

func (s *Server) registerApplications() {
	humax.Get(s.api, spec.Operation("GET", "/v1/applications", "List applications", spec.Op{CLI: "pursuit apps list --status to_apply --fields id,company,title,status"}), domain.AppFields,
		func(ctx context.Context, in *appsIn) (domain.Page[domain.Application], error) {
			q, err := in.query()
			if err != nil {
				return domain.Page[domain.Application]{}, err
			}
			return s.Svc.ListApplications(ctx, q)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications", "Create an application", spec.Op{Status: 201, CLI: "pursuit apps create --company Example --title Engineer --status to_apply"}), domain.AppFields,
		func(ctx context.Context, in *bodyIn[service.ApplicationInput]) (domain.Application, error) {
			return s.Svc.CreateApplication(ctx, in.Body)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}", "Get an application", spec.Op{CLI: "pursuit apps get APP_ID"}), domain.AppFields,
		func(ctx context.Context, in *idIn) (domain.Application, error) {
			return s.Svc.GetApplication(ctx, in.ID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("PATCH", "/v1/applications/{id}", "Update an application. status changes obey the approval rule. tracked_by links it to another application at the same company. stage_plan {labels: {stage: name}, off: [stage]} renames this application's round stages (prepared through final) and skips some; the statuses underneath do not change, and {} resets it", spec.Op{CLI: "pursuit apps update APP_ID --next-step 'Schedule call'"}), domain.AppFields,
		func(ctx context.Context, in *idBodyIn[service.ApplicationPatch]) (domain.Application, error) {
			return s.Svc.UpdateApplication(ctx, in.ID, in.Body)
		})
	s.versionedDelete(spec.Operation("DELETE", "/v1/applications/{id}", "Delete an application", spec.Op{CLI: "pursuit apps delete APP_ID"}), s.Svc.DeleteApplication)
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/transition", "Change status. A stage replaces the status and clears any outcome; waiting, needs_input, failed, rejected, withdrawn and ghosted are outcomes that keep the stage. approved requires the approve scope. submitting requires a stored approval", spec.Op{Errors: []int{409}, CLI: "pursuit apps transition APP_ID --status interviewing"}), domain.AppFields,
		func(ctx context.Context, in *idBodyIn[service.TransitionInput]) (domain.Application, error) {
			return s.Svc.Transition(ctx, in.ID, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/archive", "Archive an application. body.version is required", spec.Op{Errors: []int{409}, CLI: "pursuit apps archive APP_ID"}), domain.AppFields,
		func(ctx context.Context, in *idBodyIn[VersionInput]) (domain.Application, error) {
			return s.Svc.ArchiveApplication(ctx, in.ID, in.Body.Version)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/unarchive", "Unarchive an application. body.version is required", spec.Op{Errors: []int{409}, CLI: "pursuit apps unarchive APP_ID"}), domain.AppFields,
		func(ctx context.Context, in *idBodyIn[VersionInput]) (domain.Application, error) {
			return s.Svc.UnarchiveApplication(ctx, in.ID, in.Body.Version)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/events", "List an application's events", spec.Op{CLI: "pursuit events --application APP_ID"}), domain.EventFields,
		func(ctx context.Context, in *struct {
			SortIn
			ID string `path:"id"`
		}) (domain.Page[domain.Event], error) {
			q, err := in.query()
			if err != nil {
				return domain.Page[domain.Event]{}, err
			}
			q.ApplicationID = in.ID
			return s.Svc.ListEvents(ctx, q)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/events", "Add an event. kind is email_received, interview_scheduled, or note", spec.Op{Status: 201, CLI: "pursuit events add APP_ID --kind note --body 'Recruiter replied'"}), domain.EventFields,
		func(ctx context.Context, in *idBodyIn[service.EventInput]) (domain.Event, error) {
			return s.Svc.AddEvent(ctx, in.ID, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/tags", "Attach a tag. By name or tag_id", spec.Op{CLI: "pursuit apps tag add APP_ID --name remote"}), domain.AppFields,
		func(ctx context.Context, in *idBodyIn[service.AttachTagInput]) (domain.Application, error) {
			return s.Svc.AttachTag(ctx, in.ID, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("DELETE", "/v1/applications/{id}/tags/{tagID}", "Detach a tag", spec.Op{CLI: "pursuit apps tag remove APP_ID TAG_ID"}), domain.AppFields,
		func(ctx context.Context, in *struct {
			humax.Write
			ID    string `path:"id"`
			TagID string `path:"tagID"`
		}) (domain.Application, error) {
			return s.Svc.DetachTag(ctx, in.ID, in.TagID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/fields/{fieldID}", "Set a custom field value", spec.Op{CLI: "pursuit apps set-field APP_ID FIELD_ID --value 'Remote OK'"}), domain.AppFields,
		func(ctx context.Context, in *struct {
			humax.Write
			ID      string `path:"id"`
			FieldID string `path:"fieldID"`
			Body    service.SetFieldValueInput
		}) (domain.Application, error) {
			return s.Svc.SetFieldValue(ctx, in.ID, in.FieldID, in.Body)
		})
}

// The bodies of the pipeline routes.
type (
	EnqueueInput struct {
		Kind string `json:"kind" required:"false" doc:"prepare (the default) or submit."`
	}
	DecisionInput struct {
		IDs  []string `json:"ids" minItems:"1" doc:"The applications to decide."`
		Note string   `json:"note" required:"false"`
	}
	ApplyInput struct {
		Prepare bool   `json:"prepare" required:"false" doc:"Prepare each match now. Not with async."`
		Async   bool   `json:"async" required:"false" doc:"Enqueue each match; the default."`
		Status  string `json:"status" required:"false"`
		Company string `json:"company" required:"false"`
		Stale   bool   `json:"stale" required:"false"`
		Q       string `json:"q" required:"false"`
	}
	WorkerInput struct {
		Worker string `json:"worker" minLength:"1" doc:"The name the lease is held under."`
	}
	CompleteInput struct {
		Worker string `json:"worker" minLength:"1"`
		Status string `json:"status" minLength:"1"`
		Note   string `json:"note" required:"false"`
	}
	UseDocumentInput struct {
		DocumentID string `json:"document_id" minLength:"1" doc:"One of your documents; see GET /v1/documents."`
	}
)

// registerPipeline adds what moves an application through applying:
// capture, prepare, the work queue, approvals, and its files.
func (s *Server) registerPipeline() {
	type A = domain.Application
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/by-url", "Find an application by URL. 404 when the page is not tracked", spec.Op{}), nil,
		func(ctx context.Context, in *struct {
			humax.Fields
			URL string `query:"url" doc:"The posting's address."`
		}) (A, error) {
			return s.Svc.ApplicationByPostingURL(ctx, in.URL)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/capture", "Capture a posting. Saves the posting the user is viewing; dedupes by URL and creates status to_apply. created is false when the URL was already tracked", spec.Op{}), nil,
		func(ctx context.Context, in *bodyIn[service.ApplicationInput]) (service.CaptureResult, error) {
			return s.Svc.CapturePosting(ctx, in.Body)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/prepare", "Prepare an application. Pull questions, draft answers, and stop at awaiting_review or needs_input", spec.Op{CLI: "pursuit apply APP_ID --prepare"}), nil,
		func(ctx context.Context, in *struct {
			humax.Write
			ID     string `path:"id"`
			Worker string `query:"worker" doc:"Who prepares it."`
		}) (service.PrepareResult, error) {
			return s.Svc.Prepare(ctx, in.ID, in.Worker)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/enqueue", "Enqueue work. kind is prepare or submit", spec.Op{CLI: "pursuit apply APP_ID --async"}), nil,
		func(ctx context.Context, in *struct {
			humax.Write
			ID   string `path:"id"`
			Body *EnqueueInput
		}) (service.WorkView, error) {
			kind := "prepare"
			if in.Body != nil && in.Body.Kind != "" {
				kind = in.Body.Kind
			}
			return s.Svc.Enqueue(ctx, in.ID, kind)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/artifacts", "List artifacts. Metadata only. without limit it returns all", spec.Op{CLI: "pursuit artifacts list APP_ID"}), nil,
		func(ctx context.Context, in *idSliceIn) (domain.Page[service.ArtifactView], error) {
			rows, err := s.Svc.ListArtifacts(ctx, in.ID)
			return pageSlice(in.SliceIn, rows, err)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/questions", "List questions. Form questions and their answers. without limit it returns all", spec.Op{}), nil,
		func(ctx context.Context, in *idSliceIn) (domain.Page[service.QuestionView], error) {
			rows, err := s.Svc.ListQuestions(ctx, in.ID)
			return pageSlice(in.SliceIn, rows, err)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/check-link", "Check the posting", spec.Op{CLI: "pursuit check-links APP_ID"}), nil,
		func(ctx context.Context, in *idWrite) (service.LinkCheckView, error) {
			return s.Svc.CheckApplicationLink(ctx, in.ID)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/approvals", "Approve applications. Requires the approve scope, marks awaiting_review as approved, and enqueues submit. it does not submit a form", spec.Op{CLI: "pursuit approve APP_ID"}), nil,
		func(ctx context.Context, in *bodyIn[DecisionInput]) ([]A, error) {
			return s.Svc.Approve(ctx, in.Body.IDs, in.Body.Note)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/approvals/reject", "Reject applications. Declines prepared work and requires the approve scope. the application keeps its awaiting_review stage with outcome withdrawn and nothing is submitted", spec.Op{CLI: "pursuit reject APP_ID"}), nil,
		func(ctx context.Context, in *bodyIn[DecisionInput]) ([]A, error) {
			return s.Svc.Reject(ctx, in.Body.IDs, in.Body.Note)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/apply", "Apply in bulk. Prepare every matching application now, or enqueue them with async", spec.Op{CLI: "pursuit apply --batch status=to_apply --async"}), nil,
		func(ctx context.Context, in *bodyIn[ApplyInput]) (service.BatchResult, error) {
			b := in.Body
			if b.Prepare && b.Async {
				return service.BatchResult{}, domain.Validation("choose prepare or async").WithHint("pass only one of prepare or async")
			}
			mode := "async"
			if b.Prepare {
				mode = "prepare"
			}
			q := domain.ListQuery{Company: b.Company, Q: b.Q, Stale: b.Stale}
			if b.Status != "" {
				st, err := domain.ParseStatus(b.Status)
				if err != nil {
					return service.BatchResult{}, err
				}
				q.Status = []string{st}
			}
			return s.Svc.ApplyBatch(ctx, q, mode)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/queue/claim", "Claim work. Leases the next work item. work is null when the queue is empty. replicas use FOR UPDATE SKIP LOCKED on Postgres", spec.Op{CLI: "pursuit queue claim --worker agent-1"}), nil,
		func(ctx context.Context, in *bodyIn[WorkerInput]) (service.ClaimResult, error) {
			return s.Svc.Claim(ctx, in.Body.Worker)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/queue/{id}/heartbeat", "Heartbeat. Extend a lease before its 2 minutes run out", spec.Op{CLI: "pursuit queue heartbeat WORK_ID --worker agent-1"}), nil,
		func(ctx context.Context, in *idBodyIn[WorkerInput]) (service.WorkView, error) {
			return s.Svc.Heartbeat(ctx, in.ID, in.Body.Worker)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/queue/{id}/complete", "Complete work. Finish leased work and set the resulting status: awaiting_review, needs_input, submitted, or failed", spec.Op{CLI: "pursuit queue complete WORK_ID --worker agent-1 --status awaiting_review"}), nil,
		func(ctx context.Context, in *idBodyIn[CompleteInput]) (A, error) {
			return s.Svc.CompleteWork(ctx, in.ID, in.Body.Worker, in.Body.Status, in.Body.Note)
		})
	humax.Mutate(s.api, s.Svc.DB, spec.Operation("POST", "/v1/applications/{id}/documents", "Use one of your documents as this application's résumé or cover letter. body {document_id}. copies it as a resume_pdf or cover_letter artifact (source_document_id says which); the newest of a kind is the one sent. the main document is free; another version needs the tailored_documents feature", spec.Op{Status: 201}), nil,
		func(ctx context.Context, in *idBodyIn[UseDocumentInput]) (service.ArtifactView, error) {
			return s.Svc.UseDocument(ctx, in.ID, in.Body.DocumentID)
		})
	humax.Get(s.api, spec.Operation("GET", "/v1/applications/{id}/compare", "Kind=resume_pdf|cover_letter: the application's file next to your main document, as plain text extracted from PDF, Word or text: {default, current: {title, text, source: default|version|upload}, same}. needs tailored_documents", spec.Op{}), nil,
		func(ctx context.Context, in *struct {
			humax.Fields
			ID   string `path:"id"`
			Kind string `query:"kind" default:"resume_pdf" doc:"resume_pdf or cover_letter."`
		}) (service.Comparison, error) {
			return s.Svc.Compare(ctx, in.ID, in.Kind)
		})
}

// Document is the OpenAPI description served at /openapi.json: the routes
// registered as Huma operations, plus the plain handlers internal/spec
// lists (uploads, exports, the OAuth and account routes appkit serves).
// Both describe their types with the one schema registry.
func Document() []byte { return document() }

var document func() []byte

func init() { document = sync.OnceValue(buildDocument) }

func buildDocument() []byte {
	s := &Server{Svc: &service.Service{}}
	s.Handler()
	var doc, typed map[string]any
	if err := json.Unmarshal(spec.Document(s.api.OpenAPI().Components.Schemas), &doc); err != nil {
		panic(err)
	}
	b, err := json.Marshal(s.api.OpenAPI())
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(b, &typed); err != nil {
		panic(err)
	}
	paths := doc["paths"].(map[string]any)
	ids := map[string]bool{}
	for _, item := range paths {
		for _, op := range item.(map[string]any) {
			ids[op.(map[string]any)["operationId"].(string)] = true
		}
	}
	typedPaths, _ := typed["paths"].(map[string]any)
	for path, item := range typedPaths {
		into, _ := paths[path].(map[string]any)
		if into == nil {
			into = map[string]any{}
			paths[path] = into
		}
		for method, op := range item.(map[string]any) {
			id, _ := op.(map[string]any)["operationId"].(string)
			if into[method] != nil || ids[id] {
				panic("openapi: " + method + " " + path + " (" + id + ") is described twice")
			}
			ids[id] = true
			into[method] = op
		}
	}
	// Every schema made from a type is in the registry, whichever kind of
	// route uses it; internal/spec adds only the two it writes by hand.
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	var made map[string]any
	if b, err = json.Marshal(s.api.OpenAPI().Components.Schemas.Map()); err == nil {
		err = json.Unmarshal(b, &made)
	}
	if err != nil {
		panic(err)
	}
	for name, schema := range made {
		schemas[name] = schema
	}
	out, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return append(out, '\n')
}
