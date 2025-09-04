package usecases

import (
	"errors"
	"fmt"
	"library-api/entities"
	"library-api/interfaces"

	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	UserRepository interfaces.UserRepositoryInterface
}

func NewUserUsecase(userRepo interfaces.UserRepositoryInterface) *UserUsecase {
	return &UserUsecase{UserRepository: userRepo}
}

func (uu *UserUsecase) RegisterUser(name, password string) (entities.User, error) {
	// fmt.Println(name, password)

	byteHashedPassword, errHash := bcrypt.GenerateFromPassword([]byte(password), 4)
	if errHash != nil {
		fmt.Println(errHash)
		return entities.User{}, errHash
	}
	// fmt.Println(string(byteHashedPassword))

	// SEBELUMNYA HARUS ADA CEK APAKAH NAME SUDAH ADA (UNIQUE)
	checkUser, err := uu.UserRepository.CheckDuplicateUser(name)
	// _ = checkUser
	if err != nil {
		return entities.User{}, err
	}
	// _ = byteHashedPassword
	if checkUser == true {
		return entities.User{}, errors.New("name already exist")
	}
	return uu.UserRepository.InsertUser(name, string(byteHashedPassword))

}

func (uu *UserUsecase) LoginUser(name, password string) (entities.Token, error) {

	return entities.Token{}, nil
}
