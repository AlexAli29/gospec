package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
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

func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		panic(err)
	}
}
func create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input Create
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		reply(w, 400, Problem{"name required"})
		return
	}
	reply(w, 201, Item{"42", input.Name})
}
func get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	id := r.PathValue("id")
	if id != "42" {
		reply(w, 404, Problem{"missing"})
		return
	}
	reply(w, 200, Item{id, "alpha"})
}
func list(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	reply(w, 200, Page{r.URL.Query().Get("page"), []Item{{"42", "alpha"}}})
}
func patch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input Patch
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		reply(w, 400, Problem{"invalid patch"})
		return
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	reply(w, 200, Item{r.PathValue("id"), name})
}
func remove(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
	w.WriteHeader(204)
}

func collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list(w, r)
	case http.MethodPost:
		create(w, r)
	default:
		w.WriteHeader(405)
	}
}
func member(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/v1/items/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	r.SetPathValue("id", id)
	switch r.Method {
	case "GET":
		get(w, r)
	case "PATCH":
		patch(w, r)
	case "DELETE":
		remove(w, r)
	default:
		w.WriteHeader(405)
	}
}

func serve(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/api/v1/items":
		collection(w, r)
	case strings.HasPrefix(r.URL.Path, "/api/v1/items/"):
		member(w, r)
	default:
		http.NotFound(w, r)
	}
}

func main() {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := http.HandlerFunc(serve)
	fmt.Println("http://" + l.Addr().String())
	if err = http.Serve(l, r); err != nil {
		panic(err)
	}
}
