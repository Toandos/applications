package main

import (
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	hostingv1alpha1connect "toando.de/toando/apis/generated/app-service/v1alpha1/hostingv1alpha1connect"
)

func main() {
	server := connect.NewServer()
	hostingv1alpha1connect.RegisterAppServiceHandler(server, &Handler{})
	connecthttp.Mount(http.DefaultServeMux, server)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
