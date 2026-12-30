package main

import "net/http"

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /events", eventsHandler)
	mux.HandleFunc("GET /stats", statsHandler)

	return mux
}
