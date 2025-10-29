package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"book-api/db"
	"book-api/models"
	"book-api/routes"
)

func main() {
	db.ConnectDatabase()

	// Auto migrate the Book model
	db.DB.AutoMigrate(&models.Book{})
	fmt.Println("📚 Book table migrated successfully!")

	router := mux.NewRouter()
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "📚 Book API is running 🚀")
	}).Methods("GET")

	routes.RegisterBookRoutes(router)

	fmt.Println("Server started at http://localhost:8087")
	log.Fatal(http.ListenAndServe(":8087", router))
}
