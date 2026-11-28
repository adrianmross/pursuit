package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

// TestTagsAreTypedOperations pins what a route registered with Huma answers:
// "$schema" on object bodies, the usual error envelope, and ?fields, dry runs
// and Idempotency-Key as on the plain handlers.
func TestTagsAreTypedOperations(t *testing.T) {
	e := newEnv(t)
	post := func(path, body string, h map[string]string) (int, string, http.Header) {
		t.Helper()
		code, b, hdr := e.do(t, "POST", path, e.token, []byte(body), h)
		return code, strings.TrimSpace(string(b)), hdr
	}
	code, body, _ := post("/v1/tags", `{"name":"remote"}`, nil)
	if code != 201 || !strings.Contains(body, `"$schema":"`) || !strings.Contains(body, `/schemas/Tag.json"`) || !strings.Contains(body, `"name":"remote"`) {
		t.Fatalf("create: %d %s", code, body)
	}
	if code, body, _ := post("/v1/tags?fields=name", `{"name":"onsite"}`, nil); code != 201 || body != `{"name":"onsite"}` {
		t.Errorf("projected create: %d %s", code, body)
	}
	if code, body, _ := post("/v1/tags?dry_run=true", `{"name":"dry"}`, nil); code != 200 || !strings.Contains(body, `"dry_run":true`) || !strings.Contains(body, `"name":"dry"`) {
		t.Errorf("dry run: %d %s", code, body)
	}
	key := map[string]string{"Idempotency-Key": "k1"}
	_, first, _ := post("/v1/tags", `{"name":"hybrid"}`, key)
	if code, again, h := post("/v1/tags", `{"name":"hybrid"}`, key); code != 201 || again != first || h.Get("Idempotent-Replayed") != "true" {
		t.Errorf("replay: %d %s, first %s", code, again, first)
	}
	if code, body, _ := post("/v1/tags", `{"name":"other"}`, key); code != 409 || !strings.Contains(body, `"idempotency_mismatch"`) {
		t.Errorf("reused key: %d %s", code, body)
	}
	for name, bad := range map[string]string{"empty name": `{"name":""}`, "unknown field": `{"name":"a","nope":1}`, "long name": `{"name":"` + strings.Repeat("a", 81) + `"}`} {
		if code, body, _ := post("/v1/tags", bad, nil); code != 400 || !strings.HasPrefix(body, `{"error":{"code":"validation",`) {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}
	// What tags cannot say stays in the service: a name of only spaces.
	if code, body, _ := post("/v1/tags", `{"name":"  "}`, nil); code != 400 || !strings.Contains(body, `"validation"`) {
		t.Errorf("blank name: %d %s", code, body)
	}

	code, list := e.json(t, "GET", "/v1/tags?sort=name&limit=2", e.token, nil)
	if code != 200 || len(list["data"].([]any)) != 2 || !strings.HasSuffix(list["$schema"].(string), "/schemas/PageTag.json") {
		t.Fatalf("list: %d %v", code, list)
	}
	next := list["page"].(map[string]any)["next_cursor"].(string)
	if code, page := e.json(t, "GET", "/v1/tags?sort=name&limit=2&fields=name&cursor="+next, e.token, nil); code != 200 || len(page["data"].([]any)) != 1 || len(page["data"].([]any)[0].(map[string]any)) != 1 {
		t.Errorf("second page: %d %v", code, page)
	}
	if code, _ := e.json(t, "GET", "/v1/tags?nope=1", e.token, nil); code != 400 {
		t.Errorf("unknown query parameter: %d", code)
	}
	if code, _ := e.json(t, "GET", "/v1/tags", "", nil); code != 401 {
		t.Errorf("no token: %d", code)
	}
	id := list["data"].([]any)[0].(map[string]any)["id"].(string)
	if code, del := e.json(t, "DELETE", "/v1/tags/"+id, e.token, nil); code != 200 || del["deleted"] != true {
		t.Errorf("delete: %d %v", code, del)
	}
	if code, _ := e.json(t, "DELETE", "/v1/tags/"+id, e.token, nil); code != 404 {
		t.Errorf("delete again: %d", code)
	}
	// The schema a body names is served without a token.
	if code, schema := e.json(t, "GET", "/schemas/Tag.json", "", nil); code != 200 || schema["type"] != "object" {
		t.Errorf("schema: %d %v", code, schema)
	}
}

// TestSliceListsAndSmallResources covers the lists that are loaded whole
// (webhooks, standing answers) and the bodies whose rules are struct tags.
func TestSliceListsAndSmallResources(t *testing.T) {
	e := newEnv(t)
	post := func(path, body string) (int, string) {
		t.Helper()
		code, b, _ := e.do(t, "POST", path, e.token, []byte(body), nil)
		return code, strings.TrimSpace(string(b))
	}
	for _, k := range []string{"a", "b", "c"} {
		if code, body := post("/v1/standing", `{"key":"`+k+`","answer":"x"}`); code != 200 || !strings.Contains(body, `"key":"`+k+`"`) {
			t.Fatalf("set standing: %d %s", code, body)
		}
	}
	code, all := e.json(t, "GET", "/v1/standing", e.token, nil)
	if code != 200 || len(all["data"].([]any)) != 3 || all["page"].(map[string]any)["has_more"] != false {
		t.Fatalf("whole list: %d %v", code, all)
	}
	code, first := e.json(t, "GET", "/v1/standing?limit=2", e.token, nil)
	next, _ := first["page"].(map[string]any)["next_cursor"].(string)
	if code != 200 || len(first["data"].([]any)) != 2 || next == "" {
		t.Fatalf("first page: %d %v", code, first)
	}
	if code, rest := e.json(t, "GET", "/v1/standing?limit=2&cursor="+next, e.token, nil); code != 200 || len(rest["data"].([]any)) != 1 {
		t.Errorf("second page: %d %v", code, rest)
	}
	for _, bad := range []string{"?cursor=nope", "?sort=key", "?fields=key", "?limit=201"} {
		if code, _ := e.json(t, "GET", "/v1/standing"+bad, e.token, nil); code != 400 {
			t.Errorf("standing%s: %d", bad, code)
		}
	}
	if code, del := e.json(t, "DELETE", "/v1/standing/a", e.token, nil); code != 200 || del["deleted"] != true {
		t.Errorf("delete standing: %d %v", code, del)
	}

	// An optional field may be left out; a wrong one is refused by its tag.
	if code, body := post("/v1/webhooks", `{"url":"https://example.com/hook"}`); code != 201 || !strings.Contains(body, `"url":"https://example.com/hook"`) {
		t.Errorf("webhook without secret: %d %s", code, body)
	}
	if code, list := e.json(t, "GET", "/v1/webhooks", e.token, nil); code != 200 || len(list["data"].([]any)) != 1 {
		t.Errorf("webhooks: %d %v", code, list)
	}
	if code, body := post("/v1/fields", `{"name":"Level","type":"text"}`); code != 201 || !strings.Contains(body, `"type":"text"`) {
		t.Errorf("field: %d %s", code, body)
	}
	for name, bad := range map[string][2]string{
		"field type":    {"/v1/fields", `{"name":"Level","type":"colour"}`},
		"field no type": {"/v1/fields", `{"name":"Level"}`},
		"webhook url":   {"/v1/webhooks", `{}`},
		"empty answer":  {"/v1/standing", `{"key":"k","answer":""}`},
	} {
		if code, body := post(bad[0], bad[1]); code != 400 || !strings.HasPrefix(body, `{"error":{"code":"validation",`) {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}
}

// TestVersionedRecordsAreTypedOperations covers a record with a version:
// minimal bodies, one-field patches, and a delete that names its version.
func TestVersionedRecordsAreTypedOperations(t *testing.T) {
	e := newEnv(t)
	send := func(method, path, body string, h map[string]string) (int, string) {
		t.Helper()
		code, b, _ := e.do(t, method, path, e.token, []byte(body), h)
		return code, strings.TrimSpace(string(b))
	}
	code, co := e.json(t, "POST", "/v1/companies", e.token, map[string]any{"name": "Typed Co"})
	if code != 201 || co["version"] != float64(1) {
		t.Fatalf("create company with a name only: %d %v", code, co)
	}
	id := co["id"].(string)
	if code, body := send("PATCH", "/v1/companies/"+id, `{"version":1,"notes":"hello"}`, nil); code != 200 || !strings.Contains(body, `"notes":"hello"`) || !strings.Contains(body, `"version":2`) {
		t.Errorf("one-field patch: %d %s", code, body)
	}
	if code, body := send("PATCH", "/v1/companies/"+id, `{"version":1,"notes":"late"}`, nil); code != 409 {
		t.Errorf("stale patch: %d %s", code, body)
	}
	for name, bad := range map[string]string{"no version": `{"notes":"x"}`, "empty name": `{"version":2,"name":""}`, "unknown field": `{"version":2,"id":"x"}`} {
		if code, body := send("PATCH", "/v1/companies/"+id, bad, nil); code != 400 || !strings.Contains(body, `"validation"`) {
			t.Errorf("%s: %d %s", name, code, body)
		}
	}
	if code, got := e.json(t, "GET", "/v1/companies/"+id+"?fields=name", e.token, nil); code != 200 || len(got) != 1 || got["name"] != "Typed Co" {
		t.Errorf("projected get: %d %v", code, got)
	}

	code, role := e.json(t, "POST", "/v1/roles", e.token, map[string]any{"company_id": id, "title": "Engineer"})
	if code != 201 {
		t.Fatalf("create role: %d %v", code, role)
	}
	if code, list := e.json(t, "GET", "/v1/roles?company_id="+id+"&fields=title", e.token, nil); code != 200 || len(list["data"].([]any)) != 1 {
		t.Errorf("roles by company: %d %v", code, list)
	}
	rid := role["id"].(string)
	if code, body := send("DELETE", "/v1/roles/"+rid, "", nil); code != 400 || !strings.Contains(body, "version is required") {
		t.Errorf("delete without a version: %d %s", code, body)
	}
	if code, body := send("DELETE", "/v1/roles/"+rid+"?version=9", "", nil); code != 409 {
		t.Errorf("delete with a stale version: %d %s", code, body)
	}
	if code, body := send("DELETE", "/v1/roles/"+rid, "", map[string]string{"If-Match": `"1"`}); code != 200 || !strings.Contains(body, `"deleted":true`) {
		t.Errorf("delete by If-Match: %d %s", code, body)
	}
	if code, body := send("DELETE", "/v1/companies/"+id+"?version=2", "", nil); code != 200 || !strings.Contains(body, `"deleted":true`) {
		t.Errorf("delete by version: %d %s", code, body)
	}
}

// TestRoundsTasksAndNotesAreTypedOperations covers what hangs off an
// application: lists by offset, partial edits, and the /interviews alias.
func TestRoundsTasksAndNotesAreTypedOperations(t *testing.T) {
	e := newEnv(t)
	send := func(method, path, body string) (int, string) {
		t.Helper()
		code, b, _ := e.do(t, method, path, e.token, []byte(body), nil)
		return code, strings.TrimSpace(string(b))
	}
	code, app := e.json(t, "POST", "/v1/applications", e.token, map[string]any{"company": "Example", "title": "Engineer", "status": "screening"})
	if code != 201 {
		t.Fatalf("application: %d %v", code, app)
	}
	base := "/v1/applications/" + app["id"].(string)

	code, round := e.json(t, "POST", base+"/rounds", e.token, map[string]any{})
	if code != 201 || round["stage"] != "screening" {
		t.Fatalf("round from an empty body: %d %v", code, round)
	}
	rid := round["id"].(string)
	if code, body := send("PATCH", "/v1/rounds/"+rid, `{"set_question":{"prompt":"Why us","answer":"The work"}}`); code != 200 || !strings.Contains(body, `"prompt":"Why us?"`) {
		t.Errorf("set_question without a version: %d %s", code, body)
	}
	if code, body := send("PATCH", "/v1/rounds/"+rid, `{"notes":"replaced"}`); code != 400 {
		t.Errorf("notes without a version: %d %s", code, body)
	}
	if code, body := send("PATCH", "/v1/rounds/"+rid, `{"done":true,"set_question":null,"kind":null}`); code != 200 || !strings.Contains(body, `"done_at":"`) {
		t.Errorf("patch with explicit nulls: %d %s", code, body)
	}
	if code, list := e.json(t, "GET", base+"/interviews?fields=id", e.token, nil); code != 200 || len(list["data"].([]any)) != 1 {
		t.Errorf("alias list: %d %v", code, list)
	}
	if code, got := e.json(t, "GET", "/v1/interviews/"+rid, e.token, nil); code != 200 || got["id"] != rid {
		t.Errorf("alias get: %d %v", code, got)
	}

	if code, body := send("POST", base+"/tasks", `{"notes":"no title"}`); code != 400 {
		t.Errorf("task without a title: %d %s", code, body)
	}
	for _, title := range []string{"one", "two", "three"} {
		if code, body := send("POST", base+"/tasks", `{"title":"`+title+`"}`); code != 201 {
			t.Fatalf("task: %d %s", code, body)
		}
	}
	code, tasks := e.json(t, "GET", base+"/tasks?limit=2", e.token, nil)
	if code != 200 || len(tasks["data"].([]any)) != 2 || tasks["page"].(map[string]any)["total"] != float64(3) {
		t.Fatalf("tasks page: %d %v", code, tasks)
	}
	tid := tasks["data"].([]any)[0].(map[string]any)["id"].(string)
	if code, body := send("PATCH", "/v1/tasks/"+tid, `{"version":1,"done":true}`); code != 200 || !strings.Contains(body, `"done_at":"`) {
		t.Errorf("task done: %d %s", code, body)
	}
	if code, body := send("DELETE", "/v1/tasks/"+tid+"?version=2", ""); code != 200 {
		t.Errorf("delete task: %d %s", code, body)
	}

	code, note := e.json(t, "POST", base+"/notes/files", e.token, map[string]any{"name": "Salary research"})
	if code != 201 {
		t.Fatalf("notes file: %d %v", code, note)
	}
	if code, body := send("PATCH", "/v1/notes/"+note["id"].(string), `{"append":"more"}`); code != 200 || !strings.Contains(body, "more") {
		t.Errorf("append to a notes file: %d %s", code, body)
	}
	if code, files := e.json(t, "GET", base+"/notes/files", e.token, nil); code != 200 || len(files["data"].([]any)) != 1 {
		t.Errorf("notes files: %d %v", code, files)
	}
	if code, compiled := e.json(t, "GET", base+"/notes", e.token, nil); code != 200 || compiled["application_id"] != app["id"] {
		t.Errorf("compiled notes: %d %v", code, compiled)
	}
}

// TestAccountReadsLinksAndDocumentsAreTypedOperations covers the reads that
// take no query, a write whose body is optional, and the postings filters.
func TestAccountReadsLinksAndDocumentsAreTypedOperations(t *testing.T) {
	e := newEnv(t)
	for _, path := range []string{"/v1/features", "/v1/caps", "/v1/profile", "/v1/billing", "/v1/documents", "/v1/questions?q=x&limit=5", "/v1/links?status=LIVE&changed=false"} {
		if code, body := e.json(t, "GET", path, e.token, nil); code != 200 {
			t.Errorf("GET %s: %d %v", path, code, body)
		}
	}
	for _, path := range []string{"/v1/caps?nope=1", "/v1/profile?fields=id", "/v1/links?status=gone", "/v1/links?attention=true&changed=true", "/v1/links?changed=maybe", "/v1/answers/similar?limit=0"} {
		if code, body := e.json(t, "GET", path, e.token, nil); code != 400 {
			t.Errorf("GET %s: %d %v", path, code, body)
		}
	}
	if code, feats := e.json(t, "GET", "/v1/features", e.token, nil); code != 200 || len(feats["data"].([]any)) == 0 || feats["page"] != nil {
		t.Errorf("features: %d %v", code, feats)
	}
	// The sweep takes no body, an empty object, or an owner.
	for _, body := range []string{"", "{}", `{"owner":"me"}`} {
		if code, b, _ := e.do(t, "POST", "/v1/links/check?dry_run=true", e.token, []byte(body), nil); code != 200 {
			t.Errorf("sweep with body %q: %d %s", body, code, b)
		}
	}
	if code, b, _ := e.do(t, "PATCH", "/v1/features/smart_search", e.token, []byte(`{}`), nil); code != 400 {
		t.Errorf("feature patch without enabled: %d %s", code, b)
	}
	if code, _ := e.json(t, "GET", "/v1/documents/nope", e.token, nil); code != 404 {
		t.Errorf("missing document: %d", code)
	}
}
