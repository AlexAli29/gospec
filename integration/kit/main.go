package main

import (
	"context"
	"encoding/json"
	"fmt"
	transport "github.com/go-kit/kit/transport/http"
	"net"
	"net/http"
)

type Create struct {
	// Display name.
	Name string `json:"name" binding:"required"`
}
type Patch struct {
	Name *string `json:"name,omitempty"`
}
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type Page struct {
	Page  string `json:"page"`
	Items []Item `json:"items"`
}
type Problem struct {
	Message string `json:"message"`
}

func jsonReply(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}
func decode(_ context.Context, r *http.Request) (any, error) { return r, nil }
func handle(_ context.Context, input any) (any, error)       { return input, nil }
func create(_ context.Context, r *http.Request) (any, error) {
	var c Create
	if json.NewDecoder(r.Body).Decode(&c) != nil || c.Name == "" {
		return Problem{"name required"}, nil
	}
	return Item{"42", c.Name}, nil
}
func patch(_ context.Context, r *http.Request) (any, error) {
	var p Patch
	if json.NewDecoder(r.Body).Decode(&p) != nil {
		return Problem{"invalid patch"}, nil
	}
	name := "alpha"
	if p.Name != nil {
		name = *p.Name
	}
	return Item{r.PathValue("id"), name}, nil
}
func get(_ context.Context, r *http.Request) (any, error) {
	if r.PathValue("id") != "42" {
		return Problem{"missing"}, nil
	}
	return Item{"42", "alpha"}, nil
}
func list(_ context.Context, r *http.Request) (any, error) {
	return Page{r.URL.Query().Get("page"), []Item{{"42", "alpha"}}}, nil
}
func respond(ok, bad int) transport.EncodeResponseFunc {
	return func(_ context.Context, w http.ResponseWriter, v any) error {
		if p, isProblem := v.(Problem); isProblem {
			return jsonReply(w, bad, p)
		}
		return jsonReply(w, ok, v.(Item))
	}
}
func router() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /api/v1/items", transport.NewServer(handle, create, respond(201, 400)))
	mux.Handle("PATCH /api/v1/items/{id}", transport.NewServer(handle, patch, respond(200, 400)))
	mux.Handle("GET /api/v1/items/{id}", transport.NewServer(handle, get, respond(200, 404)))
	mux.Handle("GET /api/v1/items", transport.NewServer(handle, list, func(_ context.Context, w http.ResponseWriter, v any) error { return jsonReply(w, 200, v.(Page)) }))
	mux.Handle("DELETE /api/v1/items/{id}", transport.NewServer(handle, decode, func(_ context.Context, w http.ResponseWriter, v any) error { w.WriteHeader(204); return nil }))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
		mux.ServeHTTP(w, r)
	})
}

func main() {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := router()
	fmt.Println("http://" + l.Addr().String())
	if err = http.Serve(l, r); err != nil {
		panic(err)
	}
}
