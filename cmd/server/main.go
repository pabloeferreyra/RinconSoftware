package main

import (
	"log"
	"net/http"
	"os"

	"rinconsoftware/internal/contact"
	"rinconsoftware/internal/web"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/contact", contact.Handler)
	mux.Handle("/", web.Handler())

	addr := ":" + port

	log.Printf("Rincon Software escuchando en %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
