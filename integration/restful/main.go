package main

import (
	"fmt"
	restful "github.com/emicklei/go-restful/v3"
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

func create(req *restful.Request, res *restful.Response) {
	trace(req, res)
	var input Create
	if err := req.ReadEntity(&input); err != nil || input.Name == "" {
		res.WriteHeaderAndEntity(400, Problem{"name required"})
		return
	}
	res.WriteHeaderAndEntity(201, Item{"42", input.Name})
}
func get(req *restful.Request, res *restful.Response) {
	trace(req, res)
	id := req.PathParameter("id")
	if id != "42" {
		res.WriteHeaderAndEntity(404, Problem{"missing"})
		return
	}
	res.WriteHeaderAndEntity(200, Item{id, "alpha"})
}
func list(req *restful.Request, res *restful.Response) {
	trace(req, res)
	res.WriteHeaderAndEntity(200, Page{req.QueryParameter("page"), []Item{{"42", "alpha"}}})
}
func patch(req *restful.Request, res *restful.Response) {
	trace(req, res)
	var input Patch
	if err := req.ReadEntity(&input); err != nil {
		res.WriteHeaderAndEntity(400, Problem{"invalid patch"})
		return
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	res.WriteHeaderAndEntity(200, Item{req.PathParameter("id"), name})
}
func remove(req *restful.Request, res *restful.Response) { trace(req, res); res.WriteHeader(204) }
func trace(req *restful.Request, res *restful.Response) {
	res.AddHeader("X-Route", req.Request.Method+" "+req.Request.RequestURI)
}
func router() http.Handler {
	v := restful.NewContainer()
	ws := new(restful.WebService)
	ws.Path("/api/v1").Produces(restful.MIME_JSON).Consumes(restful.MIME_JSON)
	ws.Route(ws.POST("/items").To(create))
	ws.Route(ws.GET("/items/{id}").To(get))
	ws.Route(ws.GET("/items").To(list))
	ws.Route(ws.PATCH("/items/{id}").To(patch))
	ws.Route(ws.DELETE("/items/{id}").To(remove))
	v.Add(ws)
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
