package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ryanbays/linktree/handler"
)

func test(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.WebpageHandler)
	mux.HandleFunc("/api/", test)

	log.Println("Server is running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
