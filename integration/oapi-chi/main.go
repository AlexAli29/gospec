package main

import (
	"encoding/json"
	"example.org/oapi-chi/api"
	"fmt"
	"net"
	"net/http"
)

type service struct{}

func reply(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		panic(err)
	}
}
func (service) CreateItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input api.Create
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil || input.Name == "" {
		reply(w, 400, api.Problem{Message: "name required"})
		return
	}
	reply(w, 201, api.Item{Id: "42", Name: input.Name})
}
func (service) ReadItem(w http.ResponseWriter, r *http.Request, id string) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	if id != "42" {
		reply(w, 404, api.Problem{Message: "missing"})
		return
	}
	reply(w, 200, api.Item{Id: id, Name: "alpha"})
}
func (service) ListItems(w http.ResponseWriter, r *http.Request, q api.ListItemsParams) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	page := ""
	if q.Page != nil {
		page = *q.Page
	}
	reply(w, 200, api.Page{Page: page, Items: &[]api.Item{{Id: "42", Name: "alpha"}}})
}
func (service) ChangeItem(w http.ResponseWriter, r *http.Request, id string) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)

	var input api.Patch
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		reply(w, 400, api.Problem{Message: "invalid patch"})
		return
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	reply(w, 200, api.Item{Id: id, Name: name})
}
func (service) RemoveItem(w http.ResponseWriter, r *http.Request, id string) {
	w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
	w.WriteHeader(204)
}
func router() http.Handler { return api.Handler(service{}) }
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
