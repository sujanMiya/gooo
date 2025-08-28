package main

import (
	"fmt"
	"net/http"
)
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "<h1>Welcome to the Home Page!</h1>")	
}
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)

	fmt.Println("Starting server on :8089")
	if err := http.ListenAndServe(":8089", mux); err != nil {
		fmt.Println("Error starting server:", err)
	}
}