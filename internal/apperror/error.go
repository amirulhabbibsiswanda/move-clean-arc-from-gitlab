package apperror

type CustomError struct {
	Message    string
	StatusCode int
}

func (e *CustomError) Error() string {
	return e.Message
}

func New(statusCode int, message string) *CustomError {
	return &CustomError{
		StatusCode: statusCode,
		Message:    message,
	}
}

var (
	ErrBookNotFound           = New(404, "book not found")
	ErrBookAlreadyExists      = New(400, "book with this title already exists")
	ErrBookOutOfStock         = New(400, "book is out of stock")
	ErrInternalServer         = New(500, "an internal server error has occurred")
	ErrUserDidntBorrowTheBook = New(400, "you did not borrow book with this title")
	ErrInvalidNameOrPassword  = New(400, "invalid name or password")
	ErrNameAlreadyExists      = New(400, "name already exists")
)
