package design

import . "goa.design/goa/v3/dsl"

var _ = API("inventory", func() { Title("Inventory") })
var Item = Type("Item", func() {
	Attribute("id", String)
	Attribute("name", String)
	Required("id", "name")
})
var Page = Type("Page", func() {
	Attribute("page", String)
	Attribute("items", ArrayOf(Item))
	Required("page", "items")
})
var Create = Type("Create", func() {
	Attribute("name", String, func() { MinLength(1) })
	Required("name")
})
var Patch = Type("Patch", func() { Attribute("name", String) })
var Problem = Type("Problem", func() {
	Attribute("message", String)
	Required("message")
})
var _ = Service("items", func() {
	Method("listItems", func() {
		Payload(func() { Attribute("page", String) })
		Result(Page)
		HTTP(func() { GET("/api/v1/items"); Param("page"); Response(StatusOK) })
	})
	Method("createItem", func() {
		Payload(Create)
		Result(Item)
		Error("problem", Problem)
		HTTP(func() { POST("/api/v1/items"); Response(StatusCreated); Response("problem", StatusBadRequest) })
	})
	Method("readItem", func() {
		Payload(func() { Attribute("id", String); Required("id") })
		Result(Item)
		Error("problem", Problem)
		HTTP(func() { GET("/api/v1/items/{id}"); Response(StatusOK); Response("problem", StatusNotFound) })
	})
	Method("changeItem", func() {
		Payload(func() { Attribute("id", String); Attribute("body", Patch); Required("id", "body") })
		Result(Item)
		Error("problem", Problem)
		HTTP(func() {
			PATCH("/api/v1/items/{id}")
			Body("body")
			Response(StatusOK)
			Response("problem", StatusBadRequest)
		})
	})
	Method("removeItem", func() {
		Payload(func() { Attribute("id", String); Required("id") })
		HTTP(func() { DELETE("/api/v1/items/{id}"); Response(StatusNoContent) })
	})
})
