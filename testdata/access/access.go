package access

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

type Problem struct {
	Error string `json:"error"`
}
type Identity struct {
	User string `json:"user"`
}

func account(c *gin.Context) { c.JSON(200, Identity{"reader"}) }
func check(c *gin.Context) {
	if !strings.HasPrefix(c.GetHeader("Authorization"), "Bearer ") {
		c.AbortWithStatusJSON(401, Problem{"credentials required"})
		return
	}
	if c.GetHeader("Authorization") != "Bearer allowed" {
		c.AbortWithStatusJSON(403, Problem{"missing permission"})
		return
	}
	c.Next()
}
func key(c *gin.Context) {
	session, _ := c.Cookie("session")
	if c.GetHeader("X-Key") != "demo" && session != "demo" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, Problem{"key required"})
		return
	}
	c.Next()
}
func audit(c *gin.Context) {
	c.Header("X-Checked", "yes")
	c.Next()
}
func Routes() *gin.Engine {
	r := gin.New()
	r.Use(audit)
	r.GET("/public", account)
	private := r.Group("/private", check)
	private.GET("/me", account)
	private.GET("/extra", key, account)
	r.GET("/basic", gin.BasicAuth(gin.Accounts{"guest": "test"}), account)
	return r
}
