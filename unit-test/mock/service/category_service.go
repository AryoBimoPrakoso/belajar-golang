package service

import (
	"errors"
	"unit-test/mock/entity"
	"unit-test/mock/repository"
)

type CategoryService struct {
	Repository repository.CategoryRepository
}
/* 
	dengan cara ini func Get dapat mengakses method 
	FindById("")
*/
func (service CategoryService) Get(id string) (*entity.Category, error) {
	category := service.Repository.FindById(id)
	if category == nil {
		return nil, errors.New("Category Not Found")
	} else {
		return category, nil
	}
}