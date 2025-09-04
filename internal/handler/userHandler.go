package handler

import (
	"fmt"
	"library-api/interfaces"
	"library-api/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	Usecase interfaces.UserUsecaseInterface
}

func NewUserHandler(usecase interfaces.UserUsecaseInterface) *UserHandler {

	return &UserHandler{Usecase: usecase}
}

func (uh *UserHandler) HandleRegisterUser(c *gin.Context) {
	// fmt.Println("register")
	var reqBodyRegister dto.ReqRegister

	c.ShouldBind(&reqBodyRegister)
	// fmt.Println(reqBodyRegister)

	res, err := uh.Usecase.RegisterUser(reqBodyRegister.Name, reqBodyRegister.Password)
	if err != nil {
		fmt.Println(err, "error sampai di handler")
		c.JSON(http.StatusBadRequest, dto.ResRegister{
			Message: err.Error(),
			User:    res})
		return
	}
	c.JSON(http.StatusCreated, dto.ResRegister{
		Message: "success register",
		User:    res,
	})
}

func (uh *UserHandler) HandleLoginUser(c *gin.Context) {
	var reqBodyLogin dto.ReqLogin
	c.ShouldBind(&reqBodyLogin)

	res, err := uh.Usecase.LoginUser(reqBodyLogin.Name, reqBodyLogin.Password)
	if err != nil {
		fmt.Print(err)
		return
	}
	fmt.Println(res)
}
