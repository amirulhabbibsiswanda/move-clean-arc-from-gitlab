package interfaces

import (
	"library-api/entities"
)

type RepositoryInterface interface {
	FetchAllBooks() ([]entities.Book, error)
	SelectAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	InsertBook(title, description, cover string, quantity, authorId int) (entities.Book, error)
	InsertBorrowBook(userId, bookId int, bookName string) (entities.UserBorrowBook, error)
	DeleteBorrowBook(userId, bookId int, bookName string) (entities.UserBorrowBook, error)
}
