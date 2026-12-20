package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"time"
)

type CatalogItem struct {
	Required string    `json:"required"`
	Parent   *string   `json:"parent"`
	Note     string    `json:"note,omitempty"`
	Label    **string  `json:"label,omitempty"`
	Signed   int64     `json:"signed,string"`
	Unsigned uint64    `json:"unsigned,string"`
	Encoded  []byte    `json:"encoded"`
	Occurred time.Time `json:"occurred"`
	Name     string    `json:"default"`
	Extra    bool      `json:"x-extra"`
	Dot      int       `json:"a.b"`
	Numeric  int       `json:"1st"`
	Unicode  string    `json:"метка"`
	Path     string    `json:"a/b~c"`
}
type Envelope[T any] struct {
	Data T `json:"data"`
}
type Rows[T any] = [][]T

func read(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Route", r.Method+" "+r.URL.RequestURI())
	var row CatalogItem
	row.Required = "present"
	row.Name = "name"
	row.Signed = -9007199254740993
	row.Unsigned = 18446744073709551615
	row.Encoded = []byte{0, 1, 255}
	row.Occurred = time.Date(2024, 2, 29, 23, 59, 0, 0, time.FixedZone("east", 3*3600))
	row.Path = "a/b"
	row.Unicode = "ёж"
	var text *string
	switch r.URL.Query().Get("value") {
	case "null":
		row.Label = &text
	case "set":
		row.Note = "yes"
		text = &row.Note
		row.Label = &text
		row.Parent = text
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Envelope[Rows[CatalogItem]]{Data: Rows[CatalogItem]{{row}}})
}
func main() {
	m := http.NewServeMux()
	m.HandleFunc("GET /values", read)
	m.HandleFunc("GET /events", events)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	fmt.Println("http://" + listener.Addr().String())
	if err = http.Serve(listener, m); err != nil {
		panic(err)
	}
}
