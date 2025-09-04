package interfaces

import (
	"library-api/entities"
)

type UsecaseInterface interface {
	GetAllBooks() ([]entities.Book, error)
	GetAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	CreateBook(title, description, cover string, quantity, authorId int) (entities.Book, error)
	BorrowBook(userId int, bookName string) (entities.UserBorrowBook, error)
	ReturnBook(userId int, bookName string) (entities.UserBorrowBook, error)
}
