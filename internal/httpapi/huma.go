package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"sync"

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
			return strings.Replace(huma.DefaultSchemaNamer(t, hint), "Interview", "Round", 1)
		})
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

// ListIn is the query of a list that sorts and searches. Exported, like
// SliceIn, so another input can embed it: Huma skips an unexported embed.
type ListIn struct {
	humax.Fields
	Limit  int    `query:"limit" minimum:"1" maximum:"200" doc:"Page size, 1 to 200. Lists that return everything by default page only when it is set."`
	Cursor string `query:"cursor" doc:"page.next_cursor from the previous page, unchanged."`
	Sort   string `query:"sort" doc:"A field name, with an optional leading - for descending."`
	Q      string `query:"q" doc:"Text search."`
}

func (l *ListIn) query() (domain.ListQuery, error) {
	q := domain.ListQuery{Limit: l.Limit, Sort: l.Sort, Q: l.Q}
	if l.Cursor != "" {
		c, err := paging.DecodeCursor(l.Cursor)
		if err != nil {
			return q, err
		}
		q.Cursor = &c
	}
	return q, nil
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
}

// Document is the OpenAPI description served at /openapi.json: the routes
// internal/spec lists, plus the ones registered as Huma operations.
// ponytail: two sources merged while routes move to Huma; when the last one
// has, this is s.api.OpenAPI() and internal/spec's builder goes.
func Document() []byte { return document() }

var document func() []byte

func init() { document = sync.OnceValue(buildDocument) }

func buildDocument() []byte {
	s := &Server{Svc: &service.Service{}}
	s.Handler()
	var doc, typed map[string]any
	if err := json.Unmarshal(spec.Document(), &doc); err != nil {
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
	// A type both sources describe takes Huma's schema.
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	if c, _ := typed["components"].(map[string]any); c != nil {
		for name, schema := range c["schemas"].(map[string]any) {
			schemas[name] = schema
		}
	}
	out, err := json.Marshal(doc)
	if err != nil {
		panic(err)
	}
	return append(out, '\n')
}
