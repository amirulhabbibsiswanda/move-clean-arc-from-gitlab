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

func (u *Usecase) GetAllBooks() ([]dto.Book, error) {
	// fmt.Println("masuk usecase")

	return u.Repository.FetchAllBooks()
}

func (u *Usecase) GetAllBooksByTitle(queryTitle string) ([]entities.Book, error) {
	// fmt.Println("masuk ke usecase search")
	return u.Repository.SelectAllBooksByTitle(queryTitle)
}

func (u *Usecase) CreateBook(title, description, cover string, quantity int) (dto.ResCreateBook, error) {
	fmt.Println(title, description, cover, quantity)
	findBookByTitle, _ := u.Repository.SelectAllBooksByTitle(title)
	if len(findBookByTitle) > 0 {
		return dto.ResCreateBook{Message: "book already exists"}, errors.New("book already exists")
	}

	return u.Repository.InsertBook(title, description, cover, quantity)
	// return dto.ResCreateBook{}, nil
}
