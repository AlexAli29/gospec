package main

import (
	"encoding/json"
	"fmt"
	"github.com/valyala/fasthttp"
	"net"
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

func serve(c *fasthttp.RequestCtx) {
	path := string(c.Path())
	switch {
	case path == "/api/v1/items":
		switch string(c.Method()) {
		case "GET":
			list(c)
		case "POST":
			create(c)
		default:
			c.SetStatusCode(405)
		}
	case strings.HasPrefix(path, "/api/v1/items/"):
		id := strings.TrimPrefix(path, "/api/v1/items/")
		if id == "" || strings.Contains(id, "/") {
			c.SetStatusCode(404)
			return
		}
		c.SetUserValue("id", id)
		switch string(c.Method()) {
		case "GET":
			get(c)
		case "PATCH":
			patch(c)
		case "DELETE":
			remove(c)
		default:
			c.SetStatusCode(405)
		}
	default:
		c.SetStatusCode(404)
	}
}

func main() {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := serve
	fmt.Println("http://" + l.Addr().String())
	if err = fasthttp.Serve(l, trace(r)); err != nil {
		panic(err)
	}
}
