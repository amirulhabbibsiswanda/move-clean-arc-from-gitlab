package interfaces

import (
	"library-api/entities"
	"library-api/internal/dto"
)

type RepositoryInterface interface {
	FetchAllBooks() ([]dto.Book, error)
	SelectAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	InsertBook(title, description, cover string, quantity int) (dto.ResCreateBook, error)
}
