package repository

import (
	"shopping/models"

	"gorm.io/gorm"
)

type ItemRepository interface {
	AddItem(newItem models.Item) (models.Item, error)
	EditItemByID(id int, updatedItem models.Item) error
}

// this struct holds the database connection
type PostgresItemRepo struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &PostgresItemRepo{db: db}
}

func (r *PostgresItemRepo) AddItem(newItem models.Item) (models.Item, error) {
	err := r.db.Create(&newItem).Error
	if err != nil {
		return models.Item{}, err
	}

	return newItem, nil

}

func (r *PostgresItemRepo) EditItemByID(id int, updatedItem models.Item) error {
	updatedItem.ID = id
	err := r.db.Save(&updatedItem).Error
	if err != nil {
		return err
	}

	return nil
}
