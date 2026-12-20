package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/AlexAli29/gospec/testdata/transport"
)

type Info struct {
	Allowed bool `json:"allowed"`
}

func protected(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
		http.Error(w, "missing", http.StatusUnauthorized)
		return
	}
	if r.Header.Get("Authorization") != "Bearer browser-test" {
		http.Error(w, "invalid", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Info{Allowed: true})
}
func wait(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(204)
	select {
	case <-r.Context().Done():
		fmt.Println("canceled")
	case <-time.After(20 * time.Second):
		fmt.Println("timeout")
	}
}
func main() {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	mux := transport.WebRoutes()
	mux.HandleFunc("GET /private", protected)
	mux.HandleFunc("GET /wait", wait)
	fmt.Println("http://" + l.Addr().String())
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin, err := url.Parse(r.Header.Get("Origin"))
		if err != nil || origin.Scheme != "http" || origin.Hostname() != "127.0.0.1" {
			http.Error(w, "invalid origin", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin.String())
		w.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type,Range")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Expose-Headers", "X-Route,Content-Disposition")
		w.Header().Set("X-Route", r.Method+" "+r.RequestURI)
		if r.Method == http.MethodOptions {
			fmt.Println("preflight")
			w.WriteHeader(204)
			return
		}
		if r.URL.Path == "/wait" {
			fmt.Println("waiting")
		}
		mux.ServeHTTP(w, r)
	})}
	if err = server.Serve(l); err != nil {
		panic(err)
	}
}
