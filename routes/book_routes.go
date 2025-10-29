package routes

import (
	"book-api/controller"
	"github.com/gorilla/mux"
)

func RegisterBookRoutes(router *mux.Router) {
	router.HandleFunc("/books", controller.GetBooks).Methods("GET")
	router.HandleFunc("/books", controller.CreateBook).Methods("POST")
	router.HandleFunc("/books", controller.GetBookByID).Methods("GET").Queries("id", "{id}")
	router.HandleFunc("/books", controller.UpdateBook).Methods("PUT").Queries("id", "{id}")
	router.HandleFunc("/books", controller.DeleteBook).Methods("DELETE").Queries("id", "{id}")
}
