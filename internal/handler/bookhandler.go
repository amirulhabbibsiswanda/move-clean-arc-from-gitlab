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
			perBookDto.Author.Id = perBookEntities.Author.Id
			perBookDto.Author.Name = perBookEntities.Author.Name
			perBookDto.Author.CreatedAt = perBookEntities.Author.CreatedAt
			perBookDto.Author.UpdatedAt = perBookEntities.Author.UpdatedAt

			sliceOfBooksDto = append(sliceOfBooksDto, perBookDto)
		}
		c.JSON(http.StatusOK, sliceOfBooksDto)
		return
	}
	books, err := h.Usecase.GetAllBooks()
	if err != nil {
		fmt.Println(err, "error di handler")
		return
	}

	var dtoSliceOfBooks []dto.Book
	for _, perBook := range books {
		var dtoPerBook dto.Book
		dtoPerBook.Id = perBook.Id
		dtoPerBook.Title = perBook.Title
		dtoPerBook.Description = perBook.Description
		dtoPerBook.Quantity = perBook.Quantity
		dtoPerBook.Cover = perBook.Cover
		dtoPerBook.Author.Id = perBook.Author.Id
		dtoPerBook.Author.Name = perBook.Author.Name
		dtoPerBook.Author.CreatedAt = perBook.Author.CreatedAt
		dtoPerBook.Author.UpdatedAt = perBook.Author.UpdatedAt

		dtoSliceOfBooks = append(dtoSliceOfBooks, dtoPerBook)
	}

	c.JSON(http.StatusOK, dtoSliceOfBooks)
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
	// fmt.Println(*reqBody.Quantity, reqBody.Title, "=<<<=")
	response, errCreateBook := h.Usecase.CreateBook(reqBody.Title, reqBody.Description, reqBody.Cover, *reqBody.Quantity, reqBody.AuthorId)
	if errCreateBook != nil {
		fmt.Println(errCreateBook)
		c.JSON(http.StatusBadRequest, response)
		return
	}

	// fmt.Println(response)
	c.JSON(http.StatusCreated, dto.ResCreateBook{Message: "success create book", Book: dto.ReqCreateBook{Title: reqBody.Title, Description: reqBody.Description, Quantity: reqBody.Quantity, Cover: reqBody.Cover}})
}

func (h *BookHandler) HandleBorrowBook(c *gin.Context) {
	fmt.Println("borrows noch")
	// fmt.Print(&c.Request)
	var reqBody dto.ReqBorrowBook
	if err := c.ShouldBind(&reqBody); err != nil {
		fmt.Println(err, "error bind")
		return
	}
	// fmt.Println(reqBody)
	resBorrowBook, errUsecase := h.Usecase.BorrowBook(reqBody.UserId, reqBody.BookName)
	if errUsecase != nil {
		fmt.Println(errUsecase, "error di handler dari usecase")
		c.JSON(http.StatusBadRequest, dto.ResBorrowBook{Message: errUsecase.Error()})
		return
	}
	fmt.Println(resBorrowBook, "ini di handler, ketika berhasil borrow")

	c.JSON(http.StatusCreated, dto.ResBorrowBook{Message: "success borrow book", BorrowRecord: resBorrowBook})
}
