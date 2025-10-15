package server

import (
	"fmt"
	errorhandler "main/ErrorHandler"
	"net/http"
)

func middleware(method string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		handler(w, r)
	}
}

func getFriend(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World \n")
}

func sendMessage(w http.ResponseWriter, r *http.Request) {
	file, header, err := r.FormFile("file")
	errorhandler.ErrorHandler(err)

	defer file.Close()

	fmt.Fprintln(w, "File uploaded success as ", header.Filename)
}

func Run() {
	mux := http.NewServeMux()

	mux.HandleFunc("/vk/friends", middleware(http.MethodGet, getFriend))
	mux.HandleFunc("/vk/send", middleware(http.MethodPost, sendMessage))

	server := &http.Server{
		Addr:    "127.0.0.1:8080",
		Handler: mux,
	}

	defer server.Close()
	server.ListenAndServe()
}
