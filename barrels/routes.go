package barrels

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)


func RegisterBarrelsRoutes(router *gin.Engine, params *misc.HandlerParams) {
	barrels := router.Group("/barrels")

	barrels.GET("/",getBarrels(params))
	barrels.GET("/:id",getBarrel(params))
	barrels.GET("/:id/items",getBarrelItems(params))  
	barrels.GET("/stats/",getAllBarrels(params))
}