package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

var (
	books      = []models.Book{}
	booksMutex = &sync.RWMutex{}
	nextBookID = 1
)

func GetBooks(w http.ResponseWriter, r *http.Request) {
	booksMutex.RLock()
	defer booksMutex.RUnlock()

	query := r.URL.Query()
	categoryIDStr := query.Get("category")
	pageStr := query.Get("page")
	limitStr := query.Get("limit")

	page := 1
	limit := 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	filteredBooks := books

	if categoryIDStr != "" {
		categoryID, err := strconv.Atoi(categoryIDStr)
		if err == nil {
			filtered := []models.Book{}
			for _, book := range books {
				if book.CategoryID == categoryID {
					filtered = append(filtered, book)
				}
			}
			filteredBooks = filtered
		}
	}

	start := (page - 1) * limit
	end := start + limit

	if start >= len(filteredBooks) {
		json.NewEncoder(w).Encode([]models.Book{})
		return
	}

	if end > len(filteredBooks) {
		end = len(filteredBooks)
	}

	result := filteredBooks[start:end]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if book.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if book.Price < 0 {
		http.Error(w, "Price must be positive", http.StatusBadRequest)
		return
	}

	booksMutex.Lock()
	book.ID = nextBookID
	nextBookID++
	books = append(books, book)
	booksMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

func GetBook(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	booksMutex.RLock()
	defer booksMutex.RUnlock()

	for _, book := range books {
		if book.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	var updatedBook models.Book
	if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if updatedBook.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if updatedBook.Price < 0 {
		http.Error(w, "Price must be positive", http.StatusBadRequest)
		return
	}

	booksMutex.Lock()
	defer booksMutex.Unlock()

	for i, book := range books {
		if book.ID == id {
			updatedBook.ID = id
			books[i] = updatedBook
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedBook)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	booksMutex.Lock()
	defer booksMutex.Unlock()

	for i, book := range books {
		if book.ID == id {
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
