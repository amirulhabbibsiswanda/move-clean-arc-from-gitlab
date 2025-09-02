package interfaces

import (
	"library-api/entities"
	"library-api/internal/dto"
)

type UsecaseInterface interface {
	GetAllBooks() ([]dto.Book, error)
	GetAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	CreateBook(title, description, cover string, quantity int) (dto.ResCreateBook, error)
}

type RepositoryInterface interface {
	FetchAllBooks() ([]dto.Book, error)
	SelectAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	InsertBook(title, description, cover string, quantity int) (dto.ResCreateBook, error)
}
