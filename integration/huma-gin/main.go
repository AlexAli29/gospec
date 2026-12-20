package main

import (
	"context"
	"fmt"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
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
	Status  int    `json:"-"`
}

type Insert struct{ Body Create }
type Find struct {
	ID string `path:"id"`
}
type Change struct {
	ID   string `path:"id"`
	Body Patch
}
type Search struct {
	Page string `query:"page"`
}
type One struct{ Body Item }
type Many struct{ Body Page }

func (e *Problem) Error() string  { return e.Message }
func (e *Problem) GetStatus() int { return e.Status }
func create(_ context.Context, r *Insert) (*One, error) {
	if r.Body.Name == "" {
		return nil, &Problem{"name required", 400}
	}
	return &One{Item{"42", r.Body.Name}}, nil
}
func get(_ context.Context, r *Find) (*One, error) {
	if r.ID != "42" {
		return nil, &Problem{"missing", 404}
	}
	return &One{Item{r.ID, "alpha"}}, nil
}
func list(_ context.Context, r *Search) (*Many, error) {
	return &Many{Page{r.Page, []Item{{"42", "alpha"}}}}, nil
}
func patch(_ context.Context, r *Change) (*One, error) {
	if r.Body.Name == nil {
		return &One{Item{r.ID, "alpha"}}, nil
	}
	return &One{Item{r.ID, *r.Body.Name}}, nil
}
func remove(_ context.Context, r *Find) (*struct{}, error) { return nil, nil }
func router() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	cfg := huma.DefaultConfig("Items", "1.0.0")
	cfg.CreateHooks = nil
	api := humagin.New(r, cfg)
	api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
		u := c.URL()
		c.SetHeader("X-Route", c.Method()+" "+u.RequestURI())
		next(c)
	})
	huma.Register(api, huma.Operation{OperationID: "create", Method: "POST", Path: "/api/v1/items", DefaultStatus: 201, SkipValidateBody: true, Errors: []int{400}}, create)
	huma.Register(api, huma.Operation{OperationID: "get", Method: "GET", Path: "/api/v1/items/{id}", Errors: []int{404}}, get)
	huma.Register(api, huma.Operation{OperationID: "list", Method: "GET", Path: "/api/v1/items"}, list)
	huma.Register(api, huma.Operation{OperationID: "patch", Method: "PATCH", Path: "/api/v1/items/{id}"}, patch)
	huma.Register(api, huma.Operation{OperationID: "remove", Method: "DELETE", Path: "/api/v1/items/{id}", DefaultStatus: 204}, remove)
	if len(api.OpenAPI().Paths) != 2 {
		panic("native inventory drift")
	}
	return r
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
