package usecases

import (
	"errors"
	"fmt"
	"library-api/entities"
	"library-api/interfaces"
	"library-api/internal/dto"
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

func (u *Usecase) CreateBook(title, description, cover string, quantity, authorId int) (dto.ResCreateBook, error) {
	fmt.Println(title, description, cover, quantity)
	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(title)
	// fmt.Println(len(findBookByTitle), "=== len findbook before create")
	if len(findBookByTitle) > 0 {
		return dto.ResCreateBook{Message: "book already exists"}, errors.New("book already exists")
	}

	return u.Repository.InsertBook(title, description, cover, quantity, authorId)
	// return dto.ResCreateBook{}, nil
}

func (u *Usecase) BorrowBook(userId int, bookName string) (entities.UserBorrowBook, error) {

	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(bookName)
	// fmt.Println(len(findBookByTitle), "=== len findbook before create")
	if len(findBookByTitle) < 1 {
		return entities.UserBorrowBook{}, errors.New("book not found")
	}
	if findBookByTitle[0].Quantity < 1 {
		return entities.UserBorrowBook{}, errors.New("book out of stock")
	}

	return u.Repository.InsertBorrowBook(userId, findBookByTitle[0].Id, findBookByTitle[0].Title)
}
