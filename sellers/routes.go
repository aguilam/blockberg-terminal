package sellers

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)


func RegisterSellersRoutes(router *gin.Engine,params *misc.HandlerParams) {
	sellers := router.Group("/sellers")

	sellers.GET("",searchSeller(params))
	sellers.GET("/:id",getSeller(params))
	sellers.GET("/:id/barrels",getSellerBarrels(params))
	sellers.GET("/stats",getSellersStats(params))
	sellers.GET("/stats/top",getTopSellers(params))
}