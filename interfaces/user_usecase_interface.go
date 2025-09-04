package interfaces

import "library-api/entities"

type UserUsecaseInterface interface {
	RegisterUser(name, password string) (entities.User, error)
	LoginUser(name, password string) (entities.Token, error)
}
