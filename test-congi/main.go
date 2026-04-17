package main

import (
	"fmt"
	"net/http"
)

type Handler struct{}

func route(path string, handler http.HandlerFunc) {
	http.HandleFunc(path, handler)
}

func (h *Handler) Debug(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Method", r.Method)
	fmt.Println("URL", r.URL)
	fmt.Println("Headers", r.Header)
}

func main() {

	h := &Handler{}

	http.HandleFunc("/hello", h.Debug)
	http.ListenAndServe(":8080", nil)

}
