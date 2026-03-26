package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
	"sync"
)

var (
	categories      = []models.Category{}
	categoriesMutex = &sync.RWMutex{}
	nextCategoryID  = 1
)

func GetCategories(w http.ResponseWriter, r *http.Request) {
	categoriesMutex.RLock()
	defer categoriesMutex.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if category.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		return
	}

	categoriesMutex.Lock()
	category.ID = nextCategoryID
	nextCategoryID++
	categories = append(categories, category)
	categoriesMutex.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}
