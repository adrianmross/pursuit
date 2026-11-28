package spec

import (
	"encoding/json"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// schemas describes Go types with the registry the typed operations use, so
// a type reads the same whichever kind of route answers with it.
type schemas struct{ reg huma.Registry }

// of returns a reference to the schema of v's type, which must be named: the
// registry files an unnamed one under an empty name. A request type lists no required fields: these
// are the bodies of plain handlers, which leave that to the service.
func (g schemas) of(v any, request bool) map[string]any {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Struct && t.Name() == "" {
		panic("spec: give " + t.String() + " a name")
	}
	s := g.reg.Schema(t, true, "")
	if request {
		g.optional(s, map[*huma.Schema]bool{})
	}
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}

// optional clears the required lists of s and of every schema it holds.
func (g schemas) optional(s *huma.Schema, seen map[*huma.Schema]bool) {
	if s == nil {
		return
	}
	if s.Ref != "" {
		s = g.reg.SchemaFromRef(s.Ref)
	}
	if s == nil || seen[s] {
		return
	}
	seen[s] = true
	s.Required = nil
	g.optional(s.Items, seen)
	for _, p := range s.Properties {
		g.optional(p, seen)
	}
}
