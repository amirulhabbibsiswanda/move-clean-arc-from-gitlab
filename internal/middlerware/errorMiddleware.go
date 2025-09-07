package middlerware

import (
	"encoding/json"
	"errors"
	"fmt"
	"library-api/internal/apperror"
	"library-api/internal/dto"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func ErrorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) { //gin.Context is isolated per request
		c.Next()
		// fmt.Println(c.Errors.Last().Err, "di error middleware")
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			fmt.Println("<<<masuk sini error validator")
			validationErrors := make([]dto.ValidationErrorDetail, 0)
			for _, fe := range ve {
				validationErrors = append(validationErrors, dto.ValidationErrorDetail{
					Field:   fe.Field(),
					Message: "failed on the '" + fe.Tag() + "' tag",
				})
			}
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: validationErrors})
			return
		}

		var ce *apperror.CustomError
		if errors.As(err, &ce) {
			fmt.Println("<<<masuk sini error custom")

			c.JSON(ce.StatusCode, dto.ErrorResponse{Message: ce.Message})
			return
		}

		var unmarshalErr *json.UnmarshalTypeError
		if errors.As(err, &unmarshalErr) {
			// fmt.Println(unmarshalErr.Struct, "<<<masuk error unmarshal")
			// fmt.Println(unmarshalErr.Field, "<<<masuk error unmarshal")
			// fmt.Println(unmarshalErr.Type, "<<<masuk error unmarshal")
			// fmt.Println(unmarshalErr.Value, "<<<masuk error unmarshal")
			errMessage := fmt.Sprintf("field %s must be a %s", unmarshalErr.Field, unmarshalErr.Type)
			// fmt.Println(errMessage)
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Message: errMessage})
			return
		}
		fmt.Println("<<<<masukk error middleware yang tidak dihandle")
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Message: "An unexpected internal server error occurred"})
	}
}
