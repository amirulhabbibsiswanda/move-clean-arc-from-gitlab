package handler

import (
	"fmt"
	"library-api/interfaces"
	"library-api/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type BookHandler struct {
	Usecase interfaces.UsecaseInterface
}

func NewBookHandler(usecase interfaces.UsecaseInterface) *BookHandler {
	return &BookHandler{Usecase: usecase}
}

func (h *BookHandler) HandleGetAllBooks(c *gin.Context) {
	queryTitle := c.Query("title")
	// fmt.Println(queryTitle, "<<<")
	if queryTitle != "" {
		booksEntities, err := h.Usecase.GetAllBooksByTitle(queryTitle)
		if err != nil {
			fmt.Println(err, "error dari usecase")
			c.JSON(http.StatusInternalServerError, err)
			return
		}

		var sliceOfBooksDto []dto.Book
		for _, perBookEntities := range booksEntities {
			var perBookDto dto.Book
			perBookDto.Id = perBookEntities.Id
			perBookDto.Title = perBookEntities.Title
			perBookDto.Description = perBookEntities.Description
			perBookDto.Quantity = perBookEntities.Quantity
			perBookDto.Cover = perBookEntities.Cover

			sliceOfBooksDto = append(sliceOfBooksDto, perBookDto)
		}
		c.JSON(http.StatusOK, sliceOfBooksDto)
		return
	}
	books, err := h.Usecase.GetAllBooks()
	if err != nil {
		fmt.Println("error di handler")
		return
	}

	c.JSON(http.StatusOK, books)
}

func (h *BookHandler) HandleCreateBook(c *gin.Context) {
	// fmt.Println(c.Request.Body, "<><>")
	// jsonbyte, _ := io.ReadAll(c.Request.Body)
	// // fmt.Println(string(jsonbyte), "-----")
	// var reqBody dto.ReqCreateBook
	// json.Unmarshal(jsonbyte, &reqBody)
	// fmt.Println(reqBody.Cover)
	var reqBody dto.ReqCreateBook
	err := c.ShouldBindBodyWith(&reqBody, binding.JSON)
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusBadRequest, dto.ResCreateBook{Message: err.Error()})
		return
	}
	// fmt.Println(*reqBody.Quantity, "====")
	response, errCreateBook := h.Usecase.CreateBook(reqBody.Title, reqBody.Description, reqBody.Cover, *reqBody.Quantity)
	if errCreateBook != nil {
		fmt.Println(errCreateBook)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	// fmt.Println(response)
	c.JSON(http.StatusCreated, response)
}
