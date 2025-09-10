package handler

import (
	"fmt"
	"library-api/entities"
	"library-api/interfaces"
	"library-api/internal/dto"
	"net/http"
	"strconv"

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
	ctx := c.Request.Context()

	queryTitle := c.Query("title")
	// fmt.Println(queryTitle, "<<<")
	if queryTitle != "" {
		booksEntities, err := h.Usecase.GetAllBooksByTitle(ctx, queryTitle)
		if err != nil {
			fmt.Println(err, "error dari usecase")
			// c.JSON(http.StatusInternalServerError, err)
			c.Error(err)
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
	books, err := h.Usecase.GetAllBooks(ctx)
	if err != nil {
		fmt.Println(err, "error di handler")
		c.Error(err)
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
	ctx := c.Request.Context()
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
		// c.JSON(http.StatusBadRequest, dto.ResCreateBook{Message: err.Error()})
		c.Error(err)
		return
	}
	// fmt.Println(*reqBody.Quantity, reqBody.Title, "=<<<=")

	result, errCreateBook := h.Usecase.CreateBook(ctx, reqBody.Title, reqBody.Description, reqBody.Cover, *reqBody.Quantity, reqBody.AuthorId)
	if errCreateBook != nil {
		fmt.Println(errCreateBook)
		// c.JSON(http.StatusBadRequest, response)
		c.Error(errCreateBook)
		return
	}

	var response = dto.ResCreateBook{
		Message: "success create book",
		Book: dto.ResBook{
			Id:          result.Id,
			Title:       result.Title,
			Description: result.Description,
			Quantity:    result.Quantity,
			Cover:       result.Cover,
		},
	}

	// fmt.Println(response)
	c.JSON(http.StatusCreated, response)
}

func (h *BookHandler) HandleBorrowBook(c *gin.Context) {
	fmt.Println("borrows noch")

	ctx := c.Request.Context()

	// fmt.Print(&c.Request)
	var reqBody dto.ReqBorrowBook
	if err := c.ShouldBind(&reqBody); err != nil {
		fmt.Println(err, "error bind")
		c.Error(err)
		return
	}
	// fmt.Println(reqBody)
	id, _ := c.Get("user_id")
	// fmt.Printf("type id adalah %T \n", id)
	stringedId := id.(string)
	// fmt.Printf("type stringed id adalah %T \n", stringedId)
	userId, _ := strconv.Atoi(stringedId)
	// fmt.Println(reqBody)
	resBorrowBook, errUsecase := h.Usecase.BorrowBook(ctx, userId, reqBody.BookName)
	if errUsecase != nil {
		fmt.Println(errUsecase, "error di handler dari usecase")
		// c.JSON(http.StatusBadRequest, dto.ResBorrowBook{Message: errUsecase.Error()})
		c.Error(errUsecase)
		return
	}
	fmt.Println(resBorrowBook, "ini di handler, ketika berhasil borrow")

	var responseBorrow = dto.ResBorrowBook{
		Message: "success borrow book",
		BorrowRecord: entities.UserBorrowBook{
			BookName: resBorrowBook.BookName,
		}}
	// c.JSON(http.StatusCreated, dto.ResBorrowBook{Message: "success borrow book", BorrowRecord: resBorrowBook})
	c.JSON(http.StatusCreated, responseBorrow)
}

func (h *BookHandler) HandleBookReturning(c *gin.Context) {
	ctx := c.Request.Context()
	// fmt.Println("book returning")
	var reqBodyReturnBook dto.ReqBorrowBook
	errBindJson := c.ShouldBind(&reqBodyReturnBook)
	if errBindJson != nil {
		fmt.Println(errBindJson)
		c.Error(errBindJson)
		return
	}
	// fmt.Println(reqBodyReturnBook)
	id, _ := c.Get("user_id")
	// fmt.Printf("type id adalah %T \n", id)
	stringedId := id.(string)
	// fmt.Printf("type stringed id adalah %T \n", stringedId)
	userId, _ := strconv.Atoi(stringedId)

	res, err := h.Usecase.ReturnBook(ctx, userId, reqBodyReturnBook.BookName)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusAccepted, dto.ResBorrowBook{
		Message:      "success return book",
		BorrowRecord: res,
	})
}
