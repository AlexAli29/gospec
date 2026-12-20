package main

import (
	"context"
	"encoding/json"
	"example.org/ogen/api"
	"fmt"
	"net"
	"net/http"
)

type service struct{}

func (service) CreateItem(ctx context.Context, r *api.Create) (api.CreateItemRes, error) {
	return &api.Item{ID: "42", Name: r.Name}, nil
}
func (service) ReadItem(ctx context.Context, r api.ReadItemParams) (api.ReadItemRes, error) {
	if r.ID != "42" {
		return &api.Problem{Message: "missing"}, nil
	}
	return &api.Item{ID: r.ID, Name: "alpha"}, nil
}
func (service) ChangeItem(ctx context.Context, b *api.Patch, r api.ChangeItemParams) (api.ChangeItemRes, error) {
	return &api.Item{ID: r.ID, Name: b.Name.Or("alpha")}, nil
}
func (service) RemoveItem(context.Context, api.RemoveItemParams) error { return nil }
func (service) ListItems(ctx context.Context, r api.ListItemsParams) (*api.Page, error) {
	return &api.Page{Page: r.Page.Or(""), Items: []api.Item{{ID: "42", Name: "alpha"}}}, nil
}
func router() http.Handler {
	srv, err := api.NewServer(service{}, api.WithErrorHandler(func(_ context.Context, w http.ResponseWriter, r *http.Request, _ error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		msg := "invalid patch"
		if r.Method == "POST" {
			msg = "name required"
		}
		json.NewEncoder(w).Encode(api.Problem{Message: msg})
	}))
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
		srv.ServeHTTP(w, r)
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
