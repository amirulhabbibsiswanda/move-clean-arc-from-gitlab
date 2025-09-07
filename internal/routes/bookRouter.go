package routes

import (
	"library-api/internal/handler"
	"library-api/internal/middlerware"

	"github.com/gin-gonic/gin"
)

func BookRouter(r *gin.Engine, h *handler.BookHandler) {

	bookRouter := r.Group("/books")
	{
		bookRouter.GET("/", h.HandleGetAllBooks)
		bookRouter.POST("/", h.HandleCreateBook)
		// bookRouter.POST("/users", h.HandleBorrowBook)
		// bookRouter.DELETE("/users", h.HandleBookReturning)

	}

	protectedBookRouter := r.Group("/books")
	protectedBookRouter.Use(middlerware.AuthMiddleware())
	{
		protectedBookRouter.POST("/users", h.HandleBorrowBook)
		protectedBookRouter.DELETE("/users", h.HandleBookReturning)

	}

}
