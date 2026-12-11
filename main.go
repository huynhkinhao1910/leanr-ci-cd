package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Your code here
	http.HandleFunc("/healthz", health)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "opps")
}
