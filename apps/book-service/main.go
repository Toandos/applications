package main

import (
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"toando.de/toando/apis/generated/book_service/v1alpha1/booksv1alpha1connect"
)

func main() {
	server := connect.NewServer()
	booksv1alpha1connect.RegisterBookServiceHandler(server, &Handler{})
	connecthttp.Mount(http.DefaultServeMux, server)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
