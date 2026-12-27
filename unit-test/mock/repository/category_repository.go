package repository


import "unit-test/mock/entity"

type CategoryRepository interface {
	/* 
		parameter id string dengan return entity category
		entity yg diambil dari entity/category.go
		penggunaan pointer * bertujuan agar func FindById 
		dapat return nilai nil jika memang data yg ditemukan tidak ada
		dan juga agar service layer bisa mengecek apakah id ada/tidak
		jika tidak bisa handle Error agar lebih jelas
	*/ 
	FindById(id string) *entity.Category
}