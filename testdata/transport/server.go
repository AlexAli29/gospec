// Package transport exercises wire formats and conditional HTTP responses.
package transport

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Input struct {
	Value string `json:"value" xml:"value"`
}
type Result struct {
	Count int `json:"count" xml:"count"`
}
type Issue struct {
	Message string `json:"message"`
}

func records(w http.ResponseWriter, r *http.Request) {
	labels := r.URL.Query()["label"]
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if r.Header.Get("If-None-Match") == "v1" {
		w.WriteHeader(304)
		return
	}
	w.Header().Set("ETag", "v1")
	json.NewEncoder(w).Encode(Result{Count: len(labels)})
}
func receive(w http.ResponseWriter, r *http.Request) {
	var input Input
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/xml") {
		if xml.NewDecoder(r.Body).Decode(&input) != nil {
			http.Error(w, "invalid XML", 400)
			return
		}
	} else {
		if json.NewDecoder(r.Body).Decode(&input) != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}
	}
	result := Result{Count: len([]rune(input.Value))}
	if r.Header.Get("Accept") == "application/xml" {
		w.Header().Set("Content-Type", "application/xml")
		xml.NewEncoder(w).Encode(result)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
func upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "malformed", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	files := r.MultipartForm.File["files"]
	label := r.PostFormValue("label")
	if label == "" || len(files) < 1 {
		http.Error(w, "missing", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(Result{Count: len(files)})
}
func submit(w http.ResponseWriter, r *http.Request) {
	name := r.PostFormValue("name")
	http.SetCookie(w, &http.Cookie{Name: "lang", Value: "en", Path: "/", HttpOnly: true})
	w.Header().Set("Content-Type", "text/plain")
	io.WriteString(w, name)
}
func redirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/records", http.StatusFound)
}
func download(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename=example.bin")
	http.ServeContent(w, r, "example.bin", time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC), bytes.NewReader([]byte{0, 1, 2, 3, 255}))
}
func stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	for n := 0; n < 2; n++ {
		fmt.Fprintf(w, "data: %d\n\n", n)
		w.(http.Flusher).Flush()
	}
}
func lines(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	for n := 0; n < 2; n++ {
		enc.Encode(Result{Count: n})
	}
}
func local(w http.ResponseWriter, r *http.Request) {
	var b bytes.Buffer
	json.NewEncoder(&b).Encode(Issue{"local only"})
	var in Issue
	json.NewDecoder(&b).Decode(&in)
	w.WriteHeader(204)
}
func WebRoutes() *http.ServeMux {
	m := http.NewServeMux()
	m.HandleFunc("GET /records", records)
	m.HandleFunc("POST /upload", upload)
	m.HandleFunc("GET /download", download)
	return m
}
func Routes() *http.ServeMux {
	m := WebRoutes()
	m.HandleFunc("POST /receive", receive)
	m.HandleFunc("POST /form", submit)
	m.HandleFunc("GET /next", redirect)
	m.HandleFunc("GET /events", stream)
	m.HandleFunc("GET /lines", lines)
	m.HandleFunc("GET /local", local)
	return m
}
