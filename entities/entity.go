package entities

import "time"

type Book struct {
	Id          int
	Title       string
	Description string
	Quantity    int
	Cover       string
	Created_At  time.Time
	Updated_At  time.Time
	Deleted_At  *time.Time
	Author      Author
}

type Author struct {
	Id        int
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UserBorrowBook struct {
	BookName string `json:"book_name"`
}
