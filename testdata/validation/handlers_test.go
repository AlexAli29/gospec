package validation

import (
	"context"
	"encoding/json"
	"github.com/AlexAli29/gospec"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBindAndValidate(t *testing.T) {
	s := httptest.NewServer(Server())
	defer s.Close()
	for _, path := range []string{"/form", "/schema"} {
		for _, tc := range []struct {
			query  string
			status int
		}{
			{"", 400}, {"?page=bad", 400}, {"?page=-1", 400}, {"?page=2&label=a&label=b", 200},
		} {
			resp, err := http.Get(s.URL + path + tc.query)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tc.status {
				t.Error(path, tc, resp.StatusCode)
			}
			if tc.status == 200 {
				var q Search
				if err := json.NewDecoder(resp.Body).Decode(&q); err != nil || q.Page != 2 || strings.Join(q.Labels, ",") != "a,b" {
					t.Error(q, err)
				}
			}
			resp.Body.Close()
		}
	}
	for _, tc := range []struct {
		body   string
		status int
	}{
		{"{", 400}, {"{}", 422}, {`{"code":"ok","end":2}`, 422}, {`{"code":"OK","start":5,"end":2}`, 422}, {`{"code":"OK","start":1,"end":2}`, 200},
	} {
		resp, err := http.Post(s.URL+"/booking", "application/json", strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.status {
			t.Error(tc, resp.StatusCode)
		}
	}
	raw, issues, err := gospec.New().Build(context.Background())
	if err != nil || len(issues) != 1 || issues[0].Code != "VALIDATION" || !strings.Contains(issues[0].Message, "upper") {
		t.Fatal(err, issues)
	}
	var doc struct {
		Paths map[string]map[string]struct {
			Parameters []struct {
				Name, In, Style   string
				Explode, Required bool
				Schema            struct {
					Type    string
					Minimum int
				}
			}
		}
	}
	if err = json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/form", "/schema"} {
		p := doc.Paths[path]["get"].Parameters
		if len(p) != 2 || p[0].Name != "page" || !p[0].Required || p[0].Schema.Type != "integer" || p[0].Schema.Minimum != 1 || p[1].Name != "label" || p[1].Schema.Type != "array" || p[1].Style != "form" || !p[1].Explode {
			t.Error(path, p)
		}
	}
}
