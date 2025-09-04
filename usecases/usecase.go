package usecases

import (
	"fmt"
	"library-api/entities"
	"library-api/interfaces"
	"library-api/internal/apperror"
)

type Usecase struct {
	Repository interfaces.RepositoryInterface
}

func NewBookUsecase(repo interfaces.RepositoryInterface) *Usecase {
	return &Usecase{Repository: repo}
}

func (u *Usecase) GetAllBooks() ([]entities.Book, error) {
	// fmt.Println("masuk usecase")
	return u.Repository.FetchAllBooks()
}

func (u *Usecase) GetAllBooksByTitle(queryTitle string) ([]entities.Book, error) {
	// fmt.Println("masuk ke usecase search")
	return u.Repository.SelectAllBooksByTitle(queryTitle)
}

func (u *Usecase) CreateBook(title, description, cover string, quantity, authorId int) (entities.Book, error) {
	fmt.Println(title, description, cover, quantity)
	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(title)
	// fmt.Println(len(findBookByTitle), "=== len findbook before create")
	if len(findBookByTitle) > 0 {
		// return dto.ResCreateBook{Message: "book already exists"}, errors.New("book already exists")
		return entities.Book{}, apperror.ErrBookAlreadyExists
	}

	createdBook, err := u.Repository.InsertBook(title, description, cover, quantity, authorId)
	// return dto.ResCreateBook{}, nil
	if err != nil {
		return entities.Book{}, apperror.ErrInternalServer
	}
	return createdBook, nil
}

func (u *Usecase) BorrowBook(userId int, bookName string) (entities.UserBorrowBook, error) {

	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(bookName)
	// fmt.Println(len(findBookByTitle), "=== len findbook before create")
	if len(findBookByTitle) < 1 {
		// return entities.UserBorrowBook{}, errors.New("book not found")
		return entities.UserBorrowBook{}, apperror.ErrBookNotFound
	}
	if findBookByTitle[0].Quantity < 1 {
		// return entities.UserBorrowBook{}, errors.New("book out of stock")
		return entities.UserBorrowBook{}, apperror.ErrBookOutOfStock
	}

	return u.Repository.InsertBorrowBook(userId, findBookByTitle[0].Id, findBookByTitle[0].Title)

}

func (u *Usecase) ReturnBook(userId int, bookName string) (entities.UserBorrowBook, error) {
	// fmt.Println(userId, bookName)
	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(bookName)
	// fmt.Println(len(findBookByTitle), "=== len findbook before create")
	if len(findBookByTitle) < 1 {
		// return dto.ResCreateBook{Message: "book already exists"}, errors.New("book already exists")
		return entities.UserBorrowBook{}, apperror.ErrBookNotFound
	}

	res, err := u.Repository.DeleteBorrowBook(userId, findBookByTitle[0].Id, bookName)
	if err != nil {
		return entities.UserBorrowBook{}, apperror.ErrUserDidntBorrowTheBook
	}

	return res, nil
}
