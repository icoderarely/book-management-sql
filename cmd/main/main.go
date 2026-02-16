package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/icoderarely/book-management-sql/pkg/routes"
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)
	http.Handle("/", r)

	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", r)
}
