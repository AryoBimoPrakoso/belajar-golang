package repository

import (
	"unit-test/mock/entity"

	"github.com/stretchr/testify/mock"
)

type CategoryRepositoryMock struct {
	Mock mock.Mock
}

// ini tuh ekspektasi ketika memanggil FindById itu memanggil mock nya 
func (repository *CategoryRepositoryMock) FindById(id string) *entity.Category{
	arguments := repository.Mock.Called(id)
	// Get disini bukan func Get(id string)
	if arguments.Get(0) == nil {
		return nil
	} else {
		category := arguments.Get(0).(entity.Category)
		return &category
	}
}
