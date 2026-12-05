package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/mirzawho/example/internal/api"
	"github.com/mirzawho/example/internal/mcpapi"
	"github.com/mirzawho/example/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	dataPath := flag.String("data", "tasks.json", "task snapshot path")
	flag.Parse()

	handler, err := server.New(*dataPath, api.New, mcpapi.New)
	if err != nil {
		log.Fatalf("initialize server: %v", err)
	}
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("serve HTTP: %v", err)
	}
}
