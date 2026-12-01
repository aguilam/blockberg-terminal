package snapshots

import (
	"blockberg-terminal/misc"

	"github.com/gin-gonic/gin"
)

func RegisterSnapshotsRoutes(router *gin.Engine,params *misc.HandlerParams) {
	snapshots := router.Group("/snapshots") 
	snapshots.GET("/ ",getSnapshots(params))
	snapshots.POST("/ ",postSnapshot(params))
}