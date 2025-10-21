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

	errBind := c.ShouldBind(&reqBodyRegister)
	if errBind != nil {
		fmt.Println(errBind, " ini error bind register")
		c.Error(errBind)
		return
	}
	// fmt.Println(reqBodyRegister)

	res, err := uh.Usecase.RegisterUser(reqBodyRegister.Name, reqBodyRegister.Password)
	if err != nil {
		fmt.Println(err, "error sampai di handler")
		// c.JSON(http.StatusBadRequest, dto.ResRegister{
		// 	Message: err.Error(),
		// 	User:    res})
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, dto.ResRegister{
		Message: "success register",
		User:    res,
	})
}

func (uh *UserHandler) HandleLoginUser(c *gin.Context) {
	var reqBodyLogin dto.ReqLogin
	errBind := c.ShouldBind(&reqBodyLogin)
	if errBind != nil {
		fmt.Println(errBind, "<<<err bind di handler")
		c.Error(errBind)
		return
	}

	fmt.Println(reqBodyLogin,"nihhh")

	res, err := uh.Usecase.LoginUser(reqBodyLogin.Name, reqBodyLogin.Password)
	if err != nil {
		fmt.Println(err, "<<< err dari usecase di handler")
		c.Error(err)
		return
	}
	// fmt.Println(res, "<<res login di handler")
	c.JSON(http.StatusOK, dto.ResLogin{
		Message:     "login success",
		AccessToken: res.Token,
	})
}
