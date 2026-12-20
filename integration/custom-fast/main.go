package main

import (
	"encoding/json"
	"fmt"
	fr "github.com/fasthttp/router"
	"github.com/valyala/fasthttp"
	"net"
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

func reply(c *fasthttp.RequestCtx, code int, v any) {
	c.SetContentType("application/json")
	c.SetStatusCode(code)
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	c.SetBody(raw)
}
func create(c *fasthttp.RequestCtx) {
	var input Create
	if json.Unmarshal(c.PostBody(), &input) != nil || input.Name == "" {
		reply(c, 400, Problem{"name required"})
		return
	}
	reply(c, 201, Item{"42", input.Name})
}
func get(c *fasthttp.RequestCtx) {
	id := c.UserValue("id").(string)
	if id != "42" {
		reply(c, 404, Problem{"missing"})
		return
	}
	reply(c, 200, Item{id, "alpha"})
}
func list(c *fasthttp.RequestCtx) {
	reply(c, 200, Page{string(c.QueryArgs().Peek("page")), []Item{{"42", "alpha"}}})
}
func patch(c *fasthttp.RequestCtx) {
	var input Patch
	if json.Unmarshal(c.PostBody(), &input) != nil {
		reply(c, 400, Problem{"invalid patch"})
		return
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	reply(c, 200, Item{c.UserValue("id").(string), name})
}
func remove(c *fasthttp.RequestCtx) { c.SetStatusCode(204) }
func trace(next fasthttp.RequestHandler) fasthttp.RequestHandler {
	return func(c *fasthttp.RequestCtx) {
		c.Response.Header.Set("X-Route", string(c.Method())+" "+string(c.RequestURI()))
		next(c)
	}
}

type handlerSet struct{ dst *fr.Router }

func (s handlerSet) put(path string, h fasthttp.RequestHandler, method string) {
	s.dst.Handle(method, path, h)
}
func router() fasthttp.RequestHandler {
	v := fr.New()
	set := handlerSet{dst: v}
	set.put("/api/v1/items", create, "POST")
	set.put("/api/v1/items/{id}", get, "GET")
	set.put("/api/v1/items", list, "GET")
	set.put("/api/v1/items/{id}", patch, "PATCH")
	set.put("/api/v1/items/{id}", remove, "DELETE")
	return v.Handler
}
func main() {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := router()
	fmt.Println("http://" + l.Addr().String())
	if err = fasthttp.Serve(l, trace(r)); err != nil {
		panic(err)
	}
}
