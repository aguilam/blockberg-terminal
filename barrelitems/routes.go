package barrelitems

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)

func RegisterSignsRoutes(router *gin.Engine, params *misc.HandlerParams) {
	signs := router.Group("/signs")

	signs.GET("",getSigns(params))
	signs.POST("",postSigns(params))
	signs.GET("/:id",getSign(params)) 
	signs.GET("/stats/price",getBarrelsMaxPrices(params))
	signs.GET("/stats/benefit",getBarrelsMaxBenefit(params))
}