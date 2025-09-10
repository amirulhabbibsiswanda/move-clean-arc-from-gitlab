package middlerware

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type SSS struct {
	Message string `json:"message"`
}

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// fmt.Println("<<< SEBELUM CONTEXT.NEXT DI AUTH MIDDLEWARE")
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			// ctx.JSON(http.StatusUnauthorized, SSS{Message: "asdasd"})
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "you are not authorized"})
			return
		}

		// fmt.Println(authHeader, "<<<<<")
		stringedToken := strings.Split(authHeader, " ")
		if stringedToken[0] != "Bearer" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "invalid auth method"})
			// ctx.Error()
			return
		}

		claims := jwt.RegisteredClaims{}
		_, errParse := jwt.ParseWithClaims(stringedToken[1], &claims, func(t *jwt.Token) (any, error) {
			return []byte("rahasia"), nil
		})
		// fmt.Println(token.Valid)
		if errParse != nil {

			fmt.Println(errParse, "<<<< error parse token di auth middleware")
			fmt.Println(errParse.Error(), "<<<< error string di auth middleware")
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "error parse token"})
			return
		}
		timee, _ := claims.GetExpirationTime()
		fmt.Println(timee, "<<< expire time di auth")
		// fmt.Println(claims.Subject, claims.ID)
		ctx.Set("user_id", claims.ID)

		ctx.Next()
		// fmt.Println("<<< SETELAH CONTEXT.NEXT DI AUTH MIDDLEWARE")

	}
}
