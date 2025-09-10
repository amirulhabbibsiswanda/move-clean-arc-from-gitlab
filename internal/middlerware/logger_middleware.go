package middlerware

import (
	"library-api/pkg"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggerMiddleware(c *gin.Context) {
	startTIme := time.Now()
	c.Next()
	endTime := time.Now()
	latency := time.Since(startTIme)
	method := c.Request.Method
	path := c.Request.URL.Path
	responseStatus := c.Writer.Status()

	var err error
	if responseStatus >= 400 {
		if len(c.Errors) > 0 {
			err = c.Errors.Last().Err

			pkg.Logger.Errorw("Logger Info",
				"Method", method,
				"Path", path,
				"Response Status", responseStatus,
				"Start Time", startTIme,
				"End Time", endTime,
				"Latency", latency,
				"Error", err,
			)
		}
	} else {
		pkg.Logger.Infow("Logger Info",
			"Method", method,
			"Path", path,
			"Response Status", responseStatus,
			"Start Time", startTIme,
			"End Time", endTime,
			"Latency", latency,
		)
	}
}
