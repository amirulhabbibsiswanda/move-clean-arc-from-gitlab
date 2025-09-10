package usecases

import (
	"fmt"
	"library-api/entities"
	"library-api/interfaces"
	"library-api/internal/apperror"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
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
		return entities.User{}, apperror.ErrNameAlreadyExists
	}
	return uu.UserRepository.InsertUser(name, string(byteHashedPassword))

}

func (uu *UserUsecase) LoginUser(name, password string) (entities.Token, error) {
	// fmt.Println(name, password, "di usecase")

	user, err := uu.UserRepository.LoginAndCompare(name, password)
	if err != nil {
		fmt.Println("<<<< error dari repo di usecase")
		return entities.Token{}, err
	}
	// fmt.Println(user, "<<<ini user berhsail login di usecase")
	// fmt.Println(string(user.Id))
	stringId := strconv.Itoa(user.Id)
	// membuat jwt
	mySigningKey := []byte("rahasia")
	claims := &jwt.RegisteredClaims{
		ID:        stringId,
		Subject:   user.Name,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour)),
	}
	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	stringToken, _ := newToken.SignedString(mySigningKey)
	// fmt.Println(newToken, "ini new token")
	// fmt.Println(stringToken, "ini string token")

	return entities.Token{Token: stringToken}, nil
}
