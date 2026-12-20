package main

import (
	"encoding/json"
	"fmt"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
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
func create(c khttp.Context) error {
	w, r := c.Response(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input Create
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		reply(w, 400, Problem{"name required"})
		return nil
	}
	reply(w, 201, Item{"42", input.Name})
	return nil
}
func get(c khttp.Context) error {
	w, r := c.Response(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	id := c.Vars().Get("id")
	if id != "42" {
		reply(w, 404, Problem{"missing"})
		return nil
	}
	reply(w, 200, Item{id, "alpha"})
	return nil
}
func list(c khttp.Context) error {
	w, r := c.Response(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	reply(w, 200, Page{r.URL.Query().Get("page"), []Item{{"42", "alpha"}}})
	return nil
}
func patch(c khttp.Context) error {
	w, r := c.Response(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input Patch
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		reply(w, 400, Problem{"invalid patch"})
		return nil
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	reply(w, 200, Item{c.Vars().Get("id"), name})
	return nil
}
func remove(c khttp.Context) error {
	w, r := c.Response(), c.Request()

	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
	w.WriteHeader(204)
	return nil
}

func router() http.Handler {
	v := khttp.NewServer()
	api := v.Route("/api/v1")
	api.POST("/items", create)
	api.GET("/items/{id}", get)
	api.GET("/items", list)
	api.PATCH("/items/{id}", patch)
	api.DELETE("/items/{id}", remove)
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
