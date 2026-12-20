package main

import (
	"encoding/json"
	"fmt"
	"github.com/kataras/iris/v12"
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

func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		panic(err)
	}
}
func create(c iris.Context) {
	w, r := c.ResponseWriter(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input Create
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		reply(w, 400, Problem{"name required"})
		return
	}
	reply(w, 201, Item{"42", input.Name})
}
func get(c iris.Context) {
	w, r := c.ResponseWriter(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	id := c.Params().Get("id")
	if id != "42" {
		reply(w, 404, Problem{"missing"})
		return
	}
	reply(w, 200, Item{id, "alpha"})
}
func list(c iris.Context) {
	w, r := c.ResponseWriter(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	reply(w, 200, Page{r.URL.Query().Get("page"), []Item{{"42", "alpha"}}})
}
func patch(c iris.Context) {
	w, r := c.ResponseWriter(), c.Request()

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
	reply(w, 200, Item{c.Params().Get("id"), name})
}
func remove(c iris.Context) {
	w, r := c.ResponseWriter(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
	w.WriteHeader(204)
}

func router() http.Handler {
	v := iris.New()
	v.Post("/api/v1/items", create)
	v.Get("/api/v1/items/{id}", get)
	v.Get("/api/v1/items", list)
	v.Patch("/api/v1/items/{id}", patch)
	v.Delete("/api/v1/items/{id}", remove)
	if err := v.Build(); err != nil {
		panic(err)
	}
	return v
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
