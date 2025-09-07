package routes

import (
	"library-api/internal/handler"

	"github.com/gin-gonic/gin"
)

func UserRouter(r *gin.Engine, uh *handler.UserHandler) {

	userRouter := r.Group("/users")
	{
		userRouter.POST("/register", uh.HandleRegisterUser)
		userRouter.POST("/login", uh.HandleLoginUser)
	}

}
