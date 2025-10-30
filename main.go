package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Define a struct (like a model)
type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

var books []Book



// GET all books
func getBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books)
}

// POST new book
func createBook(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var newBook Book
	_ = json.NewDecoder(r.Body).Decode(&newBook)
	books = append(books, newBook)
	json.NewEncoder(w).Encode(newBook)
}

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to Go API!")
}

func handleRequests() {
	http.HandleFunc("/", homePage)
	http.HandleFunc("/books", getBooks)
	http.HandleFunc("/add-book", createBook)

	fmt.Println("Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func main() {
	// some initial data
	books = append(books, Book{ID: "1", Title: "Go Basics", Author: "John"})
	handleRequests()
}
