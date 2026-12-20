// Package main demonstrates a recursive persistence model and a generic HTTP helper.
package main

import (
	"example.org/groups/models"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm/schema"
	"net"
	"net/http"
	"os"
	"sync"
)

type Problem struct {
	Message string `json:"message"`
}

func reply[T any](c *gin.Context, status int, data T) { c.JSON(status, data) }
func create(c *gin.Context) {
	var group models.ProductGroup
	if err := c.ShouldBindJSON(&group); err != nil {
		reply(c, 400, Problem{"id required"})
		return
	}
	reply(c, 201, models.ProductGroup{ID: group.ID, Store: models.Store{StoreID: "root"}, Children: []models.ProductGroup{}})
}

func main() {
	meta, err := schema.Parse(&models.ProductGroup{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		panic(err)
	}
	if meta.Relationships.Relations["Children"] == nil || meta.LookUpField("StoreID") == nil {
		panic("invalid GORM relationships")
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.POST("/groups", create)
	registerArchive(r)
	if dir := os.Getenv("WEB_DIST"); dir != "" {
		r.NoRoute(gin.WrapH(http.FileServer(http.Dir(dir))))
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	fmt.Println("http://" + l.Addr().String())
	if err = http.Serve(l, r); err != nil {
		panic(err)
	}
}
