package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"example.org/swagger/models"
	"example.org/swagger/restapi"
	"example.org/swagger/restapi/operations"
	"github.com/go-openapi/loads"
	"github.com/go-openapi/runtime/middleware"
)

func item(id, name string) *models.Item  { return &models.Item{ID: &id, Name: &name} }
func failure(msg string) *models.Problem { return &models.Problem{Message: &msg} }
func router() http.Handler {
	doc, err := loads.Analyzed(restapi.SwaggerJSON, "")
	if err != nil {
		panic(err)
	}
	api := operations.NewItemsAPI(doc)
	api.ServeError = func(w http.ResponseWriter, r *http.Request, err error) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		msg := "invalid patch"
		if r.Method == "POST" {
			msg = "name required"
		}
		json.NewEncoder(w).Encode(failure(msg))
	}
	api.ListItemsHandler = operations.ListItemsHandlerFunc(func(p operations.ListItemsParams) middleware.Responder {
		if p.Page == nil {
			p.Page = new(string)
		}
		return operations.NewListItemsOK().WithPayload(&models.Page{Page: p.Page, Items: []*models.Item{item("42", "alpha")}})
	})
	api.CreateItemHandler = operations.CreateItemHandlerFunc(func(p operations.CreateItemParams) middleware.Responder {
		return operations.NewCreateItemCreated().WithPayload(item("42", *p.Body.Name))
	})
	api.ReadItemHandler = operations.ReadItemHandlerFunc(func(p operations.ReadItemParams) middleware.Responder {
		if p.ID != "42" {
			return operations.NewReadItemNotFound().WithPayload(failure("missing"))
		}
		return operations.NewReadItemOK().WithPayload(item(p.ID, "alpha"))
	})
	api.ChangeItemHandler = operations.ChangeItemHandlerFunc(func(p operations.ChangeItemParams) middleware.Responder {
		name := "alpha"
		if p.Body.Name != nil {
			name = *p.Body.Name
		}
		return operations.NewChangeItemOK().WithPayload(item(p.ID, name))
	})
	api.RemoveItemHandler = operations.RemoveItemHandlerFunc(func(p operations.RemoveItemParams) middleware.Responder {
		return operations.NewRemoveItemNoContent()
	})
	if err = api.Validate(); err != nil {
		panic(err)
	}
	h := api.Serve(nil)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
		h.ServeHTTP(w, r)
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
