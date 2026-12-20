// Command swaggerui serves an API, its contract and Swagger UI on one port.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/AlexAli29/gospec/examples/swaggerui/api"
	"github.com/AlexAli29/gospec/swaggerui"
)

//go:generate go run ../../cmd/gospec generate -strict -o openapi.json ./api

//go:embed openapi.json
var spec []byte

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	api.Register(mux)
	if err := swaggerui.Mount(mux, spec); err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("http://%s/docs/\n", listener.Addr())
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.Serve(listener))
}
