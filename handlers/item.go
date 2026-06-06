package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"shopping/models"
	"shopping/repository"
	"shopping/storage"
	"slices"
	"strconv"
	"strings"
)

type ItemHandler struct {
	repo repository.ItemRepository
}

func NewItemHandler(repo repository.ItemRepository) *ItemHandler {
	return &ItemHandler{repo: repo}
}

func (h ItemHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// decode the request body into an item struct
	var newItem models.Item
	err := json.NewDecoder(r.Body).Decode(&newItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// add the new item into database
	items, err := h.repo.AddItem(newItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// send a success response to the client-side
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(items)
	fmt.Fprintln(w, "Item added successfully")

}

func GetShoppingList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// set response header to json
	w.Header().Set("Content-Type", "application/json")

	//encode shoopingList into JSON and send response
	json.NewEncoder(w).Encode(storage.ShoppingList)

}

func GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed1", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// expecting to receive the id for a particular item frpm URL
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "missing item ID", http.StatusBadRequest)
		return
	}
	idStr := parts[2]

	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "missing item ID", http.StatusBadRequest)
		return
	}

	// search for item using its id
	for _, item := range storage.ShoppingList {

		if item.ID == idInt {
			json.NewEncoder(w).Encode(item)
			return
		}
	}

	http.Error(w, "item not found", http.StatusNotFound)

}

func (h ItemHandler) EditItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed2", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")

	// expecting to receive the id for a particular item frpm URL
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "missing item ID", http.StatusBadRequest)
		return
	}
	idStr := parts[2]

	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "missing item ID", http.StatusBadRequest)
		return
	}

	// decode request body into struct
	var updatedItem models.Item
	err = json.NewDecoder(r.Body).Decode(&updatedItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// find the item and update it
	err = h.repo.EditItemByID(idInt, updatedItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}


	http.Error(w, "item updated successfully", http.StatusOK)

}

func DeleteItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed3", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// expecting to receive the id for a particular item frpm URL
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 {
		http.Error(w, "missing item ID", http.StatusBadRequest)
		return
	}
	idStr := parts[2]

	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "missing item ID", http.StatusBadRequest)
		return
	}

	// find and delete
	for index, item := range storage.ShoppingList {
		if item.ID == idInt {
			storage.ShoppingList = slices.Delete(storage.ShoppingList, index, index+1)
			fmt.Fprintln(w, "item deleted successfully")
			return
		}
	}

	http.Error(w, "item not found", http.StatusNotFound)

}
