package api

import "github.com/gin-gonic/gin"

type Envelope[T any] struct {
	Data T `json:"data"`
}
type Account struct{ ID string }
type Label struct{ Name string }
type controller struct{}

func send[T any](c *gin.Context, status int, data T)           { c.JSON(status, Envelope[T]{data}) }
func (controller) account(c *gin.Context)                      { send(c, 200, Account{}) }
func mount(g *gin.RouterGroup, path string, f gin.HandlerFunc) { g.GET(path, f) }
func routes(r *gin.Engine) {
	g := r.Group("/v2")
	var ctl controller
	for _, row := range []struct {
		path    string
		handler gin.HandlerFunc
	}{
		{"/accounts", ctl.account}, {"/labels", func(c *gin.Context) { send(c, 202, Label{}) }},
	} {
		mount(g, row.path, row.handler)
	}
}
