package main

import (
	"fmt"
	"github.com/labstack/echo/v5"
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

// Create a new item.
//
// Reject missing display names.
func create(c *echo.Context) error {
	c.Response().Header().Set("X-Route", c.Request().Method+" "+c.Request().RequestURI)

	var input Create
	if err := c.Bind(&input); err != nil || input.Name == "" {
		return c.JSON(http.StatusBadRequest, Problem{"name required"})
	}
	return c.JSON(http.StatusCreated, Item{"42", input.Name})
}
func get(c *echo.Context) error {
	c.Response().Header().Set("X-Route", c.Request().Method+" "+c.Request().RequestURI)

	id := c.Param("id")
	if id != "42" {
		return c.JSON(404, Problem{"missing"})
	}
	return c.JSON(200, Item{id, "alpha"})
}
func list(c *echo.Context) error {
	c.Response().Header().Set("X-Route", c.Request().Method+" "+c.Request().RequestURI)
	return c.JSON(200, Page{c.QueryParam("page"), []Item{{"42", "alpha"}}})
}
func patch(c *echo.Context) error {
	c.Response().Header().Set("X-Route", c.Request().Method+" "+c.Request().RequestURI)

	var input Patch
	if err := c.Bind(&input); err != nil {
		return c.JSON(400, Problem{"invalid patch"})
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	return c.JSON(200, Item{c.Param("id"), name})
}
func remove(c *echo.Context) error {
	c.Response().Header().Set("X-Route", c.Request().Method+" "+c.Request().RequestURI)
	return c.NoContent(204)
}

func router() *echo.Echo {
	r := echo.New()
	v := r.Group("/api/v1")
	v.POST("/items", create)
	v.GET("/items/:id", get)
	v.GET("/items", list)
	v.PATCH("/items/:id", patch)
	v.DELETE("/items/:id", remove)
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
