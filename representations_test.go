package gospec

import (
	"bytes"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AlexAli29/gospec/testdata/transport"
)

func TestE10ThroughE12(t *testing.T) {
	doc := mustBuild(t, New().Dir("testdata/transport").Strict(true))
	paths := object(doc["paths"])
	if len(paths) != 9 {
		t.Fatal(paths)
	}
	if object(object(doc["components"])["schemas"])["Issue"] != nil {
		t.Fatal("local encoder escaped to response")
	}
	server := httptest.NewServer(transport.Routes())
	defer server.Close()
	client := server.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	var files bytes.Buffer
	form := multipart.NewWriter(&files)
	if err := form.WriteField("label", "demo"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		part, err := form.CreateFormFile("files", name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(part, name); err != nil {
			t.Fatal(err)
		}
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		url, header, content, body string
		status                     int
		expected                   string
	}{
		{"/records?label=a+b&label=%2B&label=%2F&label=%D1%8F&label=", "", "", "", 200, "{\"count\":5}\n"},
		{"/records", "If-None-Match:v1", "", "", 304, ""},
		{"/receive", "", jsonMedia, `{"value":"abc"}`, 200, "{\"count\":3}\n"},
		{"/receive", "Accept:application/xml", "application/xml", "<Input><value>αβ</value></Input>", 200, "<Result><count>2</count></Result>"},
		{"/receive", "", jsonMedia, `{`, 400, "invalid JSON\n"},
		{"/receive", "", "application/xml", "<", 400, "invalid XML\n"},
		{"/upload", "", form.FormDataContentType(), files.String(), 201, "{\"count\":2}\n"},
		{"/upload", "", multipartMedia, "bad", 400, "malformed\n"},
		{"/form", "", formMedia, "name=two+words%2B", 200, "two words+"},
		{"/next", "", "", "", 302, "<a href=\"/records\">Found</a>.\n\n"},
		{"/download", "", "", "", 200, string([]byte{0, 1, 2, 3, 255})},
		{"/download", "Range:bytes=1-2", "", "", 206, string([]byte{1, 2})},
		{"/download", "Range:bytes=30-40", "", "", 416, "invalid range: failed to overlap\n"},
		{"/events", "", "", "", 200, "data: 0\n\ndata: 1\n\n"},
		{"/lines", "", "", "", 200, "{\"count\":0}\n{\"count\":1}\n"},
		{"/local", "", "", "", 204, ""},
	} {
		t.Run(fmt.Sprint(tc.url, "-", tc.status), func(t *testing.T) {
			method := "GET"
			if tc.content != "" {
				method = "POST"
			}
			req, err := http.NewRequestWithContext(t.Context(), method, server.URL+tc.url, strings.NewReader(tc.body))
			if err != nil {
				t.Fatal(err)
			}
			if tc.header != "" {
				key, value, _ := strings.Cut(tc.header, ":")
				req.Header.Set(key, value)
			}
			if tc.content != "" {
				req.Header.Set("Content-Type", tc.content)
			}
			res, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil || res.StatusCode != tc.status || string(body) != tc.expected {
				t.Fatalf("%v %d %q", err, res.StatusCode, body)
			}
			op := object(object(paths[req.URL.Path])[strings.ToLower(method)])
			expected := object(object(op["responses"])[fmt.Sprint(tc.status)])
			if expected == nil {
				t.Fatal("missing status", op)
			}
			if tc.content != "" {
				format, _, _ := mime.ParseMediaType(tc.content)
				declared := object(object(object(op["requestBody"])["content"])[format])
				if declared == nil {
					t.Fatal(format, op)
				}
				if format == multipartMedia {
					files := object(object(object(declared["schema"])["properties"])["files"])
					if files["type"] != "array" || object(files["items"])["format"] != "binary" {
						t.Fatal(files)
					}
				}
			}
			if len(body) > 0 {
				media, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
				entry := object(object(expected["content"])[media])
				if err != nil || entry == nil {
					t.Fatal(media, err, expected)
				}
				if isStream(media) && (entry["x-gospec-stream"] != true || object(entry["schema"])["type"] != "string") {
					t.Fatal(entry)
				}
			} else if expected["content"] != nil {
				t.Fatal(expected)
			}
			if tc.url == "/form" && len(res.Cookies()) != 1 {
				t.Fatal(res.Header)
			}
			if tc.url == "/next" && res.Header.Get("Location") != "/records" {
				t.Fatal(res.Header)
			}
		})
	}
	list := object(object(paths["/records"])["get"])
	labels := object(array(list["parameters"])[0])
	if labels["name"] != "label" || labels["explode"] != true || labels["style"] != "form" {
		t.Fatal(list)
	}
}
