package repository

import (
	"fmt"
	"go-master-core/internal/base/repository"
	"go-master-core/internal/modules/master/model"
)

type CategoryRepository struct {
	repository.BaseRepository[model.Category]
}

func (r *CategoryRepository) FindAll() ([]*model.Category, error) {
	fmt.Println("Custom FindAll in CategoryRepository with Join Condition")
	var categories []*model.Category
	err := r.DB.Joins("JOIN some_table ON some_table.category_id = categories.id").Find(&categories).Error
	return categories, err
}
