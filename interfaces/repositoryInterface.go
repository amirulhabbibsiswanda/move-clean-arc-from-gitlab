package interfaces

import (
	"library-api/entities"
	"library-api/internal/dto"
)

type RepositoryInterface interface {
	FetchAllBooks() ([]entities.Book, error)
	SelectAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	InsertBook(title, description, cover string, quantity, authorId int) (dto.ResCreateBook, error)
	InsertBorrowBook(userId, bookId int, bookName string) (entities.UserBorrowBook, error)
}
