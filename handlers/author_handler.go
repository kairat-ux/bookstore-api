package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
	"sync"
)

var (
	authors      = []models.Author{}
	authorsMutex = &sync.RWMutex{}
	nextAuthorID = 1
)

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	authorsMutex.RLock()
	defer authorsMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author
	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if author.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	authorsMutex.Lock()
	author.ID = nextAuthorID
	nextAuthorID++
	authors = append(authors, author)
	authorsMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}
