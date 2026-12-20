package main

import (
	"example.org/oapi-gin/api"
	"fmt"
	"github.com/gin-gonic/gin"
	"net"
	"net/http"
)

type service struct{}

func trace(c *gin.Context) {
	c.Header("X-Route", c.Request.Method+" "+c.Request.RequestURI)
	c.Next()
}

func (service) CreateItem(c *gin.Context) {
	var input api.Create
	if err := c.ShouldBindJSON(&input); err != nil || input.Name == "" {
		c.JSON(http.StatusBadRequest, api.Problem{Message: "name required"})
		return
	}
	c.JSON(http.StatusCreated, api.Item{Id: "42", Name: input.Name})
}
func (service) ReadItem(c *gin.Context, id string) {

	if id != "42" {
		c.JSON(404, api.Problem{Message: "missing"})
		return
	}
	c.JSON(200, api.Item{Id: id, Name: "alpha"})
}
func (service) ListItems(c *gin.Context, q api.ListItemsParams) {
	page := ""
	if q.Page != nil {
		page = *q.Page
	}
	c.JSON(200, api.Page{Page: page, Items: &[]api.Item{{Id: "42", Name: "alpha"}}})
}
func (service) ChangeItem(c *gin.Context, id string) {
	var input api.Patch
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, api.Problem{Message: "invalid patch"})
		return
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	c.JSON(200, api.Item{Id: id, Name: name})
}
func (service) RemoveItem(c *gin.Context, id string) { c.Status(204) }

func router() http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(trace)
	api.RegisterHandlers(r, service{})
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
