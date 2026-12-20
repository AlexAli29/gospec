package main

import (
	"encoding/json"
	"fmt"
	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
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
func create(c *context.Context) {
	var w http.ResponseWriter = c.ResponseWriter
	r := c.Request

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input Create
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		reply(w, 400, Problem{"name required"})
		return
	}
	reply(w, 201, Item{"42", input.Name})
}
func get(c *context.Context) {
	var w http.ResponseWriter = c.ResponseWriter
	r := c.Request

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	id := c.Input.Param(":id")
	if id != "42" {
		reply(w, 404, Problem{"missing"})
		return
	}
	reply(w, 200, Item{id, "alpha"})
}
func list(c *context.Context) {
	var w http.ResponseWriter = c.ResponseWriter
	r := c.Request

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	reply(w, 200, Page{r.URL.Query().Get("page"), []Item{{"42", "alpha"}}})
}
func patch(c *context.Context) {
	var w http.ResponseWriter = c.ResponseWriter
	r := c.Request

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
	reply(w, 200, Item{c.Input.Param(":id"), name})
}
func remove(c *context.Context) {
	var w http.ResponseWriter = c.ResponseWriter
	r := c.Request

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
	w.WriteHeader(204)
}

func router() http.Handler {
	v := web.NewControllerRegister()
	v.Post("/api/v1/items", create)
	v.Get("/api/v1/items/:id", get)
	v.Get("/api/v1/items", list)
	v.Patch("/api/v1/items/:id", patch)
	v.Delete("/api/v1/items/:id", remove)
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
