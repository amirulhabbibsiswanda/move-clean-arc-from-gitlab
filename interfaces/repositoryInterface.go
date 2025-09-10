package interfaces

import (
	"context"
	"library-api/entities"
)

type RepositoryInterface interface {
	FetchAllBooks(ctx context.Context) ([]entities.Book, error)
	SelectAllBooksByTitle(ctx context.Context, queryTitle string) ([]entities.Book, error)
	InsertBook(ctx context.Context, title, description, cover string, quantity, authorId int) (entities.Book, error)
	// InsertBorrowBook(ctx context.Context, userId, bookId int, bookName string) (entities.UserBorrowBook, error)
	// DeleteBorrowBook(ctx context.Context, userId, bookId int, bookName string) (entities.UserBorrowBook, error)
	TransactionInsertBorrowBook(ctx context.Context, userId, bookId int, bookName string) error
	TransactionReturnBook(ctx context.Context, userId, bookId int, bookName string) error
}
