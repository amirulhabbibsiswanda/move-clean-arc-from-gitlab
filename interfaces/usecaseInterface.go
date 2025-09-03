package interfaces

import (
	"library-api/entities"
	"library-api/internal/dto"
)

type UsecaseInterface interface {
	GetAllBooks() ([]entities.Book, error)
	GetAllBooksByTitle(queryTitle string) ([]entities.Book, error)
	CreateBook(title, description, cover string, quantity, authorId int) (dto.ResCreateBook, error)
	BorrowBook(userId int, bookName string) (entities.UserBorrowBook, error)
}
