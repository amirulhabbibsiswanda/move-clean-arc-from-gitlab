package handler

import (
	"encoding/json"
	"library-api/internal/dto"
	"library-api/mock"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestBookHandler_GetAllBooks_NoSearchQuery_ShouldReturnAllBooks(t *testing.T) {

	ctrl := gomock.NewController(t)
	mockUsecase := mock.NewMockUsecaseInterface(ctrl)
	// defer ctrl.Finish()

	expectedBooks := []dto.Book{
		dto.Book{Id: 1, Title: "harus kuat", Description: "bagus nich", Quantity: 1, Cover: "http://"},
		dto.Book{Id: 2, Title: "buku bagus", Description: "wkwkwk", Quantity: 2, Cover: "http://l"}}

	mockUsecase.EXPECT().GetAllBooks().Return(expectedBooks, nil)

	bookHandler := NewBookHandler(mockUsecase)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, "/books", nil)
	c.Request = req

	bookHandler.HandleGetAllBooks(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var actualResponse []dto.Book
	err := json.Unmarshal(w.Body.Bytes(), &actualResponse)
	assert.NoError(t, err)
	assert.Equal(t, expectedBooks, actualResponse)
}
