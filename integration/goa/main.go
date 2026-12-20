package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	"example.org/goa/gen/http/items/server"
	"example.org/goa/gen/items"
	goahttp "goa.design/goa/v3/http"
)

type service struct{}

func (service) CreateItem(ctx context.Context, r *items.Create) (*items.Item, error) {
	return &items.Item{ID: "42", Name: r.Name}, nil
}
func (service) ReadItem(ctx context.Context, r *items.ReadItemPayload) (*items.Item, error) {
	if r.ID != "42" {
		return nil, &items.Problem{Message: "missing"}
	}
	return &items.Item{ID: r.ID, Name: "alpha"}, nil
}
func (service) ChangeItem(ctx context.Context, r *items.ChangeItemPayload) (*items.Item, error) {
	name := "alpha"
	if r.Body.Name != nil {
		name = *r.Body.Name
	}
	return &items.Item{ID: r.ID, Name: name}, nil
}
func (service) RemoveItem(context.Context, *items.RemoveItemPayload) error { return nil }
func (service) ListItems(ctx context.Context, r *items.ListItemsPayload) (*items.Page, error) {
	var page string
	if r.Page != nil {
		page = *r.Page
	}
	return &items.Page{Page: page, Items: []*items.Item{{ID: "42", Name: "alpha"}}}, nil
}

type failure struct {
	Message string `json:"message"`
}

func (failure) StatusCode() int { return http.StatusBadRequest }
func formatError(_ context.Context, err error) goahttp.Statuser {
	var problem *items.Problem
	if errors.As(err, &problem) {
		return failure{problem.Message}
	}
	return failure{"name required"}
}
func router() http.Handler {
	mux := goahttp.NewMuxer()
	srv := server.New(items.NewEndpoints(service{}), mux, goahttp.RequestDecoder, goahttp.ResponseEncoder, nil, formatError)
	server.Mount(mux, srv)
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
