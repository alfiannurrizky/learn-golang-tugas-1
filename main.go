package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Category struct {
	ID int64 `json:"id"`
	NAME string `json:"name"`
	DESCRIPTION string `json:"description"`
}

var categories = []Category{
	{ID: 1, NAME: "buah", DESCRIPTION: "buah segar"},
	{ID: 2, NAME: "sayur", DESCRIPTION: "sayur segar"},
}

func findCategoryIndex(id int64) int {
	for i, c := range categories {
		if c.ID == id {
			return i
		}
	}
	return -1
}


// GET /categories
func getCategories(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(categories)

}

// POST /categories
func createCategory(w http.ResponseWriter, r *http.Request) {
	var category Category

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	category.ID = int64(len(categories) + 1)
	categories = append(categories, category)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}

// GET /categories/{id}
func getCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	index := findCategoryIndex(id)
	if index == -1 {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories[index])
}


// PUT /categories/{id}
func updateCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	index := findCategoryIndex(id)
	if index == -1 {
		http.NotFound(w, r)
		return
	}

	var updated Category
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	categories[index].NAME = updated.NAME
	categories[index].DESCRIPTION = updated.DESCRIPTION

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories[index])
}

// DELETE /categories/{id}
func deleteCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.ParseInt(idStr, 10, 64)

	index := findCategoryIndex(id)
	if index == -1 {
		http.NotFound(w, r)
		return
	}

	categories = append(categories[:index], categories[index+1:]...)

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	http.HandleFunc("GET /api/categories", getCategories)
	http.HandleFunc("POST /api/categories", createCategory)
	http.HandleFunc("GET /api/categories/{id}", getCategory)
	http.HandleFunc("PUT /api/categories/{id}", updateCategory)
	http.HandleFunc("DELETE /api/categories/{id}", deleteCategory)

	log.Println("Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}