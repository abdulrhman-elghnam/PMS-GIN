package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const requestIDHeader = "X-Request-ID"

func RequestID(c *gin.Context) {
	id := c.GetHeader(requestIDHeader)
	if uuid.Validate(id) != nil {
		id = uuid.NewString()
	}
	c.Header(requestIDHeader, id)
}
