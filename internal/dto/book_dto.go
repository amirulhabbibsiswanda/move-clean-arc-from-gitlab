package dto

import "library-api/entities"

type Book struct {
	Id          int    `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Quantity    int    `json:"quantity,omitempty"`
	Cover       string `json:"cover,omitempty"`
	Author      entities.Author
}

type ReqCreateBook struct {
	Title       string `json:"title,omitempty" binding:"required,max=35"`
	Description string `json:"description,omitempty" binding:"required"`
	Quantity    *int   `json:"quantity,omitempty" binding:"required,gte=-0"`
	Cover       string `json:"cover,omitempty"`
	AuthorId    int    `json:"author_id,omitempty" binding:"required"`
}

type ResCreateBook struct {
	Message string        `json:"message"`
	Book    ReqCreateBook `json:"book"`
}

type ReqBorrowBook struct {
	UserId   int    `json:"user_id"`
	BookName string `json:"book_name"`
}

type ResBorrowBook struct {
	Message      string                  `json:"message"`
	BorrowRecord entities.UserBorrowBook `json:"borrow_record,omitempty"`
}
