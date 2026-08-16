package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const apiVersion = "1.1.0"

func (h *Handler) SystemInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service":         "hilltalk-api",
		"version":         apiVersion,
		"mode":            h.Config.Mode,
		"currentSemester": h.Config.CurrentSemester,
	})
}
