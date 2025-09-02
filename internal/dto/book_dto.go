package dto

type Book struct {
	Id          int
	Title       string
	Description string
	Quantity    int
	Cover       string
}

type ReqCreateBook struct {
	Title       string `json:"title" binding:"required,max=35"`
	Description string `json:"description" binding:"required"`
	Quantity    *int   `json:"quantity" binding:"required,gte=-0"`
	Cover       string `json:"cover"`
}

type ResCreateBook struct {
	Message string `json:"message"`
}
