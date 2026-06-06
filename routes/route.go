package routes

import (
	"shopping/handlers"
	"shopping/repository"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)


func Router(db *gorm.DB) *mux.Router {
	repo := repository.NewItemRepository(db)
	handlers := handlers.NewItemHandler(repo)

	r := mux.NewRouter()

	// define routes
	// http.HandleFunc("/shoppinglist", handlers.GetShoppingList)
	r.HandleFunc("/items/add", handlers.AddItem)
	// http.HandleFunc("/item/{id}", handlers.GetItemByID)
	r.HandleFunc("/edit/{id}", handlers.EditItemByID)
	// http.HandleFunc("/delete/{id}", handlers.DeleteItemByID)

	return r
}