package types

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)

func RegisterTypesRoutes(router *gin.Engine,params *misc.HandlerParams) {
	types := router.Group("/types")

	types.GET("/",getAllTypes(params))
	types.GET("/:id",getType(params))
}