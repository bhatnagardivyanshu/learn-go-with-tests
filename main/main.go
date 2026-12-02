package main

import (
	httpserver "learn-go-with-tests/http-server"
	"log"
	"net/http"
)

type InMemoryPlayerStore struct{}

func (i *InMemoryPlayerStore) GetPlayerScore(name string) int {
	return 123
}

func (i *InMemoryPlayerStore) RecordWin(name string) {

}

func main() {
	// set handler function for incoming requests
	// handler := http.HandlerFunc(httpserver.PlayerServer)
	// start the http server
	server := &httpserver.PlayerServer{&InMemoryPlayerStore{}}
	log.Fatal(http.ListenAndServe(":5001", server))
}
