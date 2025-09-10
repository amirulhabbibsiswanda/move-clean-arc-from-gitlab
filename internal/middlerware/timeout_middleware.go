package middlerware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

const RequestTimeoutInSecond = 3

func TimeoutMiddleware(c *gin.Context) {
	newDeadline := time.Now().Add(RequestTimeoutInSecond * time.Second)
	newCtx, cancel := context.WithDeadline(c.Request.Context(), newDeadline)
	defer cancel()

	c.Request = c.Request.WithContext(newCtx)

	c.Next()
}
