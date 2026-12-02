package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	return mux
}
func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "OK"})
}

func main() {
	log.Println("projection ouvindo em :8083")
	log.Fatal(http.ListenAndServe(":8083", newMux()))
}
