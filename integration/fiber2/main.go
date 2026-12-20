package main

import (
	"fmt"
	"github.com/gofiber/fiber/v2"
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
func create(c *fiber.Ctx) error {
	c.Set("X-Route", c.Method()+" "+c.OriginalURL())

	var input Create
	if err := c.BodyParser(&input); err != nil || input.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(Problem{"name required"})
	}
	return c.Status(http.StatusCreated).JSON(Item{"42", input.Name})
}
func get(c *fiber.Ctx) error {
	c.Set("X-Route", c.Method()+" "+c.OriginalURL())

	id := c.Params("id")
	if id != "42" {
		return c.Status(404).JSON(Problem{"missing"})
	}
	return c.Status(200).JSON(Item{id, "alpha"})
}
func list(c *fiber.Ctx) error {
	c.Set("X-Route", c.Method()+" "+c.OriginalURL())
	return c.Status(200).JSON(Page{c.Query("page"), []Item{{"42", "alpha"}}})
}
func patch(c *fiber.Ctx) error {
	c.Set("X-Route", c.Method()+" "+c.OriginalURL())

	var input Patch
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(Problem{"invalid patch"})
	}
	name := "alpha"
	if input.Name != nil {
		name = *input.Name
	}
	return c.Status(200).JSON(Item{c.Params("id"), name})
}
func remove(c *fiber.Ctx) error {
	c.Set("X-Route", c.Method()+" "+c.OriginalURL())
	return c.SendStatus(204)
}

func router() *fiber.App {
	r := fiber.New()
	v := r.Group("/api/v1")
	v.Post("/items", create)
	v.Get("/items/:id", get)
	v.Get("/items", list)
	v.Patch("/items/:id", patch)
	v.Delete("/items/:id", remove)
	return r
}
func main() {

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	r := router()
	fmt.Println("http://" + l.Addr().String())
	if err = r.Listener(l); err != nil {
		panic(err)
	}
}
