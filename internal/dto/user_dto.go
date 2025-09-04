package dto

import "library-api/entities"

type ReqRegister struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ResRegister struct {
	Message string `json:"message"`
	User    entities.User
}

type ReqLogin struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type ResLogin struct {
	Message     string         `json:"message"`
	AccessToken entities.Token `json:"access_token"`
}
