package main

import (
	"fmt"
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
}

func trace(c *gin.Context) {
	c.Header("X-Route", c.Request.Method+" "+c.Request.RequestURI)
	c.Next()
}

// Create a new item.
//
// Reject missing display names.
func create(c *gin.Context) {
	var input Create
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, Problem{"name required"})
		return
	}
	c.JSON(http.StatusCreated, Item{"42", input.Name})
}
func get(c *gin.Context) {
	id := c.Param("id")
	if id != "42" {
		c.JSON(404, Problem{"missing"})
		return
	}
	c.JSON(200, Item{id, "alpha"})
}
func list(c *gin.Context) { c.JSON(200, Page{c.Query("page"), []Item{{"42", "alpha"}}}) }
func patch(c *gin.Context) {
	var input Patch
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, Problem{"invalid patch"})
		return
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	c.JSON(200, Item{c.Param("id"), name})
}
func remove(c *gin.Context) { c.Status(204) }

func router() *gin.Engine {
	r := gin.New()
	api := r.Group("/api", trace)
	v := api.Group("/v1")
	v.POST("/items", create)
	v.GET("/items/:id", get)
	v.GET("/items", list)
	v.PATCH("/items/:id", patch)
	v.DELETE("/items/:id", remove)
	return r
}
func main() {
	gin.SetMode(gin.ReleaseMode)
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
