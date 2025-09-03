package handler

import "library-api/interfaces"

type UserHandler struct {
	Usecase interfaces.UsecaseInterface
}

func NewUserHandler(usecase interfaces.UsecaseInterface) *UserHandler {

	return &UserHandler{Usecase: usecase}
}
