package main

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
)

func main() {
	http.Handle("/", templ.Handler(Index()))

	log.Println("Serving fe/ at http://localhost:3001")
	log.Fatal(http.ListenAndServe(":3001", nil))
}
