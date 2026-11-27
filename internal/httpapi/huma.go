package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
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
	s.api = humax.New(mux, "Pursuit", version.Version, func(c *huma.Config) { c.OpenAPIPath = "" })
	s.registerTags()
	s.registerFields()
	s.registerWebhooks()
	s.registerStanding()
	s.registerCompanies()
	s.registerRoles()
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

// pageSlice is the page of rows that in asks for.
// ponytail: httpx.PageSlice's paging, repeated; move both onto one function
// in appkit's paging when another app needs it.
func pageSlice[T any](in *SliceIn, rows []T, err error) (domain.Page[T], error) {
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
			return pageSlice(in, rows, err)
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
			return pageSlice(in, rows, err)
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
