//go:build archive

package main

import (
	"example.org/groups/archive"
	"github.com/gin-gonic/gin"
)

func registerArchive(r *gin.Engine) {
	r.GET("/archive", func(c *gin.Context) { reply(c, 200, archive.ProductGroup{Key: "archive"}) })
}
