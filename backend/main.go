package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	instance := os.Getenv("INSTANCE")
	if instance == "" {
		instance = "backend-" + port
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "OK")
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Handled by %s\n", instance)
		fmt.Fprintf(w, "Path: %s\n", r.URL.Path)
	})

	addr := ":" + port
	log.Printf("%s listening on %s", instance, addr)

	log.Fatal(http.ListenAndServe(addr, mux))
}
