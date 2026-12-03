package main

import (
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	generatedconnect "toando.de/library-sdk/generated/generatedconnect"
)

func main() {
	server := connect.NewServer()
	generatedconnect.RegisterBookServiceHandler(server, &Handler{})
	connecthttp.Mount(http.DefaultServeMux, server)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
