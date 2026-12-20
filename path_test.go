package gospec

import (
	"strings"
	"testing"
)

func TestE10HostAndPatterns(t *testing.T) {
	b := fixture(t, `import "net/http"
 func read(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)}
 func custom(path string,h http.HandlerFunc){}
 func bind(){
  m:=http.NewServeMux()
  m.HandleFunc("GET files.example.org/assets/{path...}",read)
  custom("/users/{id:[0-9]{2,5}}",read)
  custom("/search/*rest",read)
 }`).Adapters(Adapter{Symbol: Selector{Package: "example.org/api", Name: "custom"}, Action: Register, Method: "GET", Handler: 1})
	paths := object(mustBuild(t, b)["paths"])
	operation := func(path string) Object { return object(object(paths[path])["get"]) }
	assets := operation("/assets/{path}")
	if len(array(assets["servers"])) != 1 || object(array(assets["servers"])[0])["url"] != "//files.example.org" {
		t.Fatal(assets)
	}
	for _, path := range []string{"/assets/{path}", "/search/{rest}"} {
		params := array(operation(path)["parameters"])
		if len(params) != 1 || object(params[0])["x-gospec-wildcard"] != true || object(params[0])["required"] != true {
			t.Fatal(path, params)
		}
	}
	params := array(operation("/users/{id}")["parameters"])
	if len(params) != 1 || object(object(params[0])["schema"])["pattern"] != "^(?:[0-9]{2,5})$" {
		t.Fatal(params)
	}
	if _, _, err := b.Dialect("2").Build(t.Context()); err == nil || !strings.Contains(err.Error(), "host") {
		t.Fatal(err)
	}
}
