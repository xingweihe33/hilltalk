package utils

import (
	"github.com/gin-gonic/gin"
	"strconv"
)

func IDParam(c *gin.Context, name string) (int64, bool) {
	value, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || value <= 0 {
		Error(c, 400, "INVALID_ARGUMENT", "资源 ID 必须是正整数", map[string]string{"field": name})
		return 0, false
	}
	return value, true
}
