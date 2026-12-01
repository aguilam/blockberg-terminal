package misc

import "github.com/gin-gonic/gin"

func Ping(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"status":  "ok",
		"version": "1.0.0",
	})
}