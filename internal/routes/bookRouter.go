package routes

import (
	"library-api/internal/handler"

	"github.com/gin-gonic/gin"
)

func BookRouter(r *gin.Engine, h *handler.BookHandler) {

	bookRouter := r.Group("/books")
	{
		bookRouter.GET("/", h.HandleGetAllBooks)
		bookRouter.POST("/", h.HandleCreateBook)
		bookRouter.POST("/users", h.HandleBorrowBook)
		bookRouter.DELETE("/users", h.HandleBookReturning)

	}
}
