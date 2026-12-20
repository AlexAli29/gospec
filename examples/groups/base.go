//go:build !archive

package main

import "github.com/gin-gonic/gin"

func registerArchive(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) { c.Status(204) })
}
