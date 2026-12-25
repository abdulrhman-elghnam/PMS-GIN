package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type appController struct{ service appService }

func (a appController) health(c *gin.Context) {
	if err := a.service.pingDatabase(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "database unreachable"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
