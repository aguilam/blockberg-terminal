package items

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)

func RegisterItemsRoutes(router *gin.Engine, params *misc.HandlerParams) {
	items := router.Group("/items")

	items.GET("",searchItems(params))
	items.GET("/:id",getItemInfoHandler(params))
	items.GET("/:id/signs",getSignsByItem(params))
	items.GET("/:id/snapshots",getSnapshotsByItem(params))
	items.GET("/stats/stored",GetTopStoredItems(params))
	items.GET("/stats/barrels",getTopSellingBarrelItems(params))
}