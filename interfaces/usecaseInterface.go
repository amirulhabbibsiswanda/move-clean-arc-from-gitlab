package interfaces

import (
	"context"
	"library-api/entities"
)

type UsecaseInterface interface {
	GetAllBooks(ctx context.Context) ([]entities.Book, error)
	GetAllBooksByTitle(ctx context.Context, queryTitle string) ([]entities.Book, error)
	CreateBook(ctx context.Context, title, description, cover string, quantity, authorId int) (entities.Book, error)
	BorrowBook(ctx context.Context, userId int, bookName string) (entities.UserBorrowBook, error)
	ReturnBook(ctx context.Context, userId int, bookName string) (entities.UserBorrowBook, error)
}
