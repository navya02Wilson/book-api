package controller

import (
	"encoding/json"
	"book-api/models"
	"book-api/db"
	"net/http"
)

func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	json.NewDecoder(r.Body).Decode(&book)
	db.DB.Create(&book)
	json.NewEncoder(w).Encode(book)
}

func GetBooks(w http.ResponseWriter, r *http.Request)  {
	var books []models.Book
	db.DB.Find(&books)
	json.NewEncoder(w).Encode(books)
}

func GetBookByID(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query().Get("id")
	var book models.Book
	result := db.DB.First(&book, params)
	if result.Error != nil {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(book)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query().Get("id")
	var book models.Book
	db.DB.First(&book, params)
	json.NewDecoder(r.Body).Decode(&book)
	db.DB.Save(&book)
	json.NewEncoder(w).Encode(book)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query().Get("id")
	var book models.Book
	db.DB.Delete(&book, params)
	w.WriteHeader(http.StatusNoContent)
}