package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

const upstreamNode = "https://mainnet.base.org"

var upstreamClient = &http.Client{
	Timeout: 5 * time.Second,
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Ok")
}

func main() {
	mux := http.NewServeMux() //Create own isolated router

	mux.HandleFunc("GET /health", healthHandler)

	fmt.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
