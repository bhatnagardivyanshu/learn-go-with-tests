package main

import (
	"log"
	"net/http"
)

func main() {
	// set handler function for incoming requests
	// handler := http.HandlerFunc(httpserver.PlayerServer)
	// start the http server
	server := PlayerServer{NewInMemoryPlayerStore()}
	log.Fatal(http.ListenAndServe(":5001", server))
}
