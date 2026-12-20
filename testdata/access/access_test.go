package access

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccess(t *testing.T) {
	app := Routes()
	if len(app.Routes()) != 4 {
		t.Fatal(app.Routes())
	}
	for _, tc := range []struct {
		path, auth, kind string
		status           int
	}{
		{"/public", "", "", 200}, {"/private/me", "", "", 401}, {"/private/me", "Bearer denied", "", 403},
		{"/private/me", "Bearer allowed", "", 200}, {"/private/extra", "Bearer allowed", "", 401},
		{"/private/extra", "Bearer allowed", "cookie", 200}, {"/private/extra", "Bearer allowed", "key", 200},
		{"/basic", "", "", 401}, {"/basic", "", "basic", 200},
	} {
		r := httptest.NewRequest("GET", tc.path, nil)
		r.Header.Set("Authorization", tc.auth)
		switch tc.kind {
		case "cookie":
			r.AddCookie(&http.Cookie{Name: "session", Value: "demo"})
		case "key":
			r.Header.Set("X-Key", "demo")
		case "basic":
			r.SetBasicAuth("guest", "test")
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("X-Checked") != "yes" {
			t.Fatal(tc, w.Code)
		}
		if tc.status == 200 && w.Body.String() != `{"user":"reader"}` {
			t.Fatal(tc, w.Body.String())
		}
		if tc.status != 200 && tc.path != "/basic" && w.Body.Len() == 0 {
			t.Fatal(tc)
		}
	}
}
