package sellers

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)


func RegisterSellersRoutes(router *gin.Engine,params *misc.HandlerParams) {
	sellers := router.Group("/sellers")

	sellers.GET("/seller/",searchSeller(params))
	sellers.GET("/seller/:id",getSeller(params))
	sellers.GET("/stats/top",getTopSellers(params))
}