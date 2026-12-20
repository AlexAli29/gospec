package gospec

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func accessBuilder() *Builder {
	return New().Dir("testdata/access").Strict(true).Adapters(Adapter{
		Symbol: Selector{Package: "example.org/access", Name: "key"}, Action: Authorize,
		Security: []Requirement{
			{{ID: "Key", Definition: Object{"type": "apiKey", "in": "header", "name": "X-Key"}}},
			{{ID: "Session", Definition: Object{"type": "apiKey", "in": "cookie", "name": "session"}}},
		},
	})
}
func TestAccess(t *testing.T) {
	doc := mustBuild(t, accessBuilder())
	op := func(path string) Object { return object(object(object(doc["paths"])[path])["get"]) }
	if len(object(object(doc["components"])["securitySchemes"])) != 4 {
		t.Fatal(doc["components"])
	}
	for path, want := range map[string][]any{
		"/public":        nil,
		"/basic":         {Object{"Basic": []any{}}},
		"/private/me":    {Object{"Bearer": []any{}}},
		"/private/extra": {Object{"Bearer": []any{}, "Key": []any{}}, Object{"Bearer": []any{}, "Session": []any{}}},
	} {
		got := op(path)
		if !reflect.DeepEqual(array(got["security"]), want) {
			t.Fatal(path, got)
		}
		responses := object(got["responses"])
		if responses["200"] == nil || want != nil && responses["401"] == nil || strings.HasPrefix(path, "/private") && responses["403"] == nil {
			t.Fatal(path, responses)
		}
		if len(array(got["parameters"])) != 0 {
			t.Fatal("credentials leaked into parameters", got)
		}
		if object(object(responses["200"])["headers"])["X-Checked"] == nil {
			t.Fatal("missing engine middleware", path)
		}
	}
	if _, _, err := accessBuilder().Dialect("2").Build(t.Context()); err == nil {
		t.Fatal("cookie and bearer are not representable in Swagger 2")
	}
}
func TestUnknownAccess(t *testing.T) {
	b := fixture(t, `import "net/http"
 func handler(w http.ResponseWriter,r *http.Request){if r.Header.Get("X-Mode")=="" {http.Error(w,"no",401);return};w.WriteHeader(204)}
 func setup(){http.HandleFunc("GET /x",handler)}`)
	raw, issues, err := b.Build(t.Context())
	if err != nil || len(issues) != 1 || issues[0].Code != "SECURITY" || !strings.Contains(string(raw), "x-gospec-security") {
		t.Fatal(err, issues, string(raw))
	}
	if _, _, err = b.Strict(true).Build(t.Context()); err == nil {
		t.Fatal("unresolved authorization")
	}
}
func TestSecurityInvariants(t *testing.T) {
	scheme := Object{"type": "oauth2", "flows": Object{"authorizationCode": Object{"authorizationUrl": "https://example.org/authorize", "tokenUrl": "https://example.org/token", "scopes": Object{"read": "Read"}}}}
	defs := Object{"oauth": scheme}
	if !validScheme(scheme, false) || !validScheme(Object{"type": "basic"}, true) || !validScheme(Object{"type": "openIdConnect", "openIdConnectUrl": "https://example.org/oidc"}, false) {
		t.Fatal(scheme)
	}
	for _, raw := range []any{true, []any{12}, []any{Object{"unknown": []any{}}}, []any{Object{"oauth": "x"}}, []any{Object{"oauth": []any{"bad"}}}, []any{Object{"oauth": []any{"read", "read"}}}} {
		if err := validateSecurity(Object{"security": raw}, defs, false); err == nil {
			t.Fatal(raw)
		}
	}
	if err := validateSecurity(Object{"security": []any{Object{"oauth": []any{"read"}}, Object{}}}, defs, false); err != nil {
		t.Fatal(err)
	}
	for _, adapter := range []Adapter{
		{Symbol: Selector{"a", "", "key"}, Action: Authorize},
		{Symbol: Selector{"a", "", "key"}, Action: Authorize, Security: []Requirement{{{ID: "secret", Definition: Object{}}}}},
	} {
		if err := adapter.validate(); err == nil {
			t.Fatal(adapter)
		}
	}
	b := accessBuilder().Operations(OperationRule{"override", func(ctx context.Context, op *Operation) error {
		if op.Path == "/public" {
			op.Definition["security"] = []Object{}
			op.Definition["tags"] = []string{"anonymous"}
		}
		return nil
	}})
	doc := mustBuild(t, b)
	if array(object(object(object(doc["paths"])["/public"])["get"])["security"]) == nil {
		t.Fatal(doc)
	}
	if _, _, err := b.Plugins(Plugin{"broken", func(_ context.Context, d Object) error {
		delete(object(object(d["components"])["securitySchemes"]), "Basic")
		return nil
	}}).Build(t.Context()); err == nil || !strings.Contains(err.Error(), "Basic") {
		t.Fatal(err)
	}
	if _, _, err := b.Operations(OperationRule{"problem", func(context.Context, *Operation) error { return errors.New("rejected") }}).Build(t.Context()); err == nil || !strings.Contains(err.Error(), "problem") {
		t.Fatal(err)
	}
}
