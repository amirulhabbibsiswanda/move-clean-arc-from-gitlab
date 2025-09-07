package interfaces

import "library-api/entities"

type UserRepositoryInterface interface {
	InsertUser(name, password string) (entities.User, error)
	CheckDuplicateUser(name string) (bool, error)
	LoginAndCompare(name, password string) (entities.User, error)
}
