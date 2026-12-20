package api

import (
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestRoutes(t *testing.T) {
	r := gin.New()
	routes(r)
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/v2/accounts", 200, `{"data":{"ID":""}}`}, {"/v2/labels", 202, `{"data":{"Name":""}}`},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.status || w.Body.String() != tc.body {
			t.Fatal(tc, w.Code, w.Body)
		}
	}
}
