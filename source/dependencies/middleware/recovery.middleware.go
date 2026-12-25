package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"app/source/dependencies/exception"
)

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, cause any) {
		exception.Fail(c, fmt.Errorf("panic: %v", cause))
	})
}
