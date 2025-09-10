package usecases

import (
	"context"
	"fmt"
	"library-api/entities"
	"library-api/interfaces"
	"library-api/internal/apperror"
)

type Usecase struct {
	Repository interfaces.RepositoryInterface
	TxManager  interfaces.TxManagerInterface
}

func NewBookUsecase(repo interfaces.RepositoryInterface, txManager interfaces.TxManagerInterface) *Usecase {
	return &Usecase{Repository: repo, TxManager: txManager}

}

func (u *Usecase) GetAllBooks(ctx context.Context) ([]entities.Book, error) {
	// fmt.Println("masuk usecase")
	// u.TxManager.BeginTx(ctx)
	// ctx := context.Background()
	// tx,err := u.TxManager.BeginTransaction(ctx)
	// tx.Rollback()
	return u.Repository.FetchAllBooks(ctx)
}

func (u *Usecase) GetAllBooksByTitle(ctx context.Context, queryTitle string) ([]entities.Book, error) {
	// fmt.Println("masuk ke usecase search")
	return u.Repository.SelectAllBooksByTitle(ctx, queryTitle)
}

func (u *Usecase) CreateBook(ctx context.Context, title, description, cover string, quantity, authorId int) (entities.Book, error) {
	// ctx.Value()
	// cc := context.WithValue(ctx, "key", )
	fmt.Println(title, description, cover, quantity)
	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(ctx, title)
	// fmt.Println(len(findBookByTitle), "=== len findbook before create")
	if len(findBookByTitle) > 0 {
		// return dto.ResCreateBook{Message: "book already exists"}, errors.New("book already exists")
		return entities.Book{}, apperror.ErrBookAlreadyExists
	}

	createdBook, err := u.Repository.InsertBook(ctx, title, description, cover, quantity, authorId)
	// return dto.ResCreateBook{}, nil
	if err != nil {
		return entities.Book{}, apperror.ErrInternalServer
	}
	return createdBook, nil
}

func (u *Usecase) BorrowBook(ctx context.Context, userId int, bookName string) (entities.UserBorrowBook, error) {

	findBookByTitle, errFindBook := u.Repository.SelectAllBooksByTitle(ctx, bookName)
	if errFindBook != nil {
		return entities.UserBorrowBook{}, apperror.ErrInternalServer
	}
	if len(findBookByTitle) < 1 {
		return entities.UserBorrowBook{}, apperror.ErrBookNotFound
	}
	// fmt.Println(ctx.Value(repositroy.TxKey{}), "di borrow usecase")
	errDoTransaction := u.TxManager.DoTransaction(ctx, func(ctx context.Context) error {
		errQueryRepo := u.Repository.TransactionInsertBorrowBook(ctx, userId, findBookByTitle[0].Id, bookName)
		if errQueryRepo != nil {
			return errQueryRepo
		}
		return nil
	})

	if errDoTransaction != nil {
		fmt.Println(errDoTransaction, " error do transaction >> ")
		return entities.UserBorrowBook{}, errDoTransaction
	}
	return entities.UserBorrowBook{BookName: findBookByTitle[0].Title}, nil

}

func (u *Usecase) ReturnBook(ctx context.Context, userId int, bookName string) (entities.UserBorrowBook, error) {
	// fmt.Println(userId, bookName)
	findBookByTitle, errFindBookByTitle := u.Repository.SelectAllBooksByTitle(ctx, bookName)
	if errFindBookByTitle != nil {
		return entities.UserBorrowBook{}, apperror.ErrInternalServer
	}
	if len(findBookByTitle) < 1 {
		return entities.UserBorrowBook{}, apperror.ErrBookNotFound
	}

	errDoTransaction := u.TxManager.DoTransaction(ctx, func(ctx context.Context) error {
		errQueryRepo := u.Repository.TransactionReturnBook(ctx, userId, findBookByTitle[0].Id, bookName)
		if errQueryRepo != nil {
			return errQueryRepo
		}

		return nil
	})

	if errDoTransaction != nil {
		return entities.UserBorrowBook{}, errDoTransaction
	}

	return entities.UserBorrowBook{BookName: findBookByTitle[0].Title}, nil

}
