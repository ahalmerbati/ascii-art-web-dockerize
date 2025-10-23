package server

import (
	"ascii-art-web-dockerize/handlers"
	"fmt"
	"net/http"
)

func StartServer() error {
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "" {
			handlers.HandleError(w, http.StatusNotFound)
			return
		}
		fs.ServeHTTP(w, r)
	})))

	http.HandleFunc("/", handlers.HomeHandler)

	http.HandleFunc("/ascii-art", handlers.AsciiArtHandler)

	http.HandleFunc("/save", handlers.SaveHandler)

	fmt.Println("The server has started at http://localhost:8080")

	return http.ListenAndServe(":8080", nil)
}
