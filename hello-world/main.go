package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	nodeName := os.Getenv("NODE_NAME")
	podName := os.Getenv("POD_NAME")

	w.Header().Set("Content-Type", "text/plain")
	if podName != "" && nodeName != "" {
		w.Header().Set("X-Served-By", fmt.Sprintf("%s (node: %s)", podName, nodeName))
	}
	fmt.Fprintf(w, "Hello, World!\n")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK\n")
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/health", healthHandler)

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
