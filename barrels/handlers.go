package barrels

import (
	"blockberg-terminal/db"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getBarrel(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "barrels.one.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		id := ctx.Param("id")
		intId, err := strconv.Atoi(id)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid barrel id"})
			return
		}
		info, err := db.GetBarrelInfo(conn, intId, ctx)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		if info == nil {
			ctx.Error(err)
			ctx.JSON(http.StatusNotFound, gin.H{"error": "barrel not found"})
			return
		}
		ctx.JSON(http.StatusOK, info)
	}
}

func getBarrelItems(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
	    ctx.JSON(200,gin.H{
	      "items": "items",
	    })
	}
}

func getBarrelSigns(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.barrels.signs.handlers")
		defer span.End()
		conn,err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		barrelId := ctx.Param("id")
		intId, err := strconv.Atoi(barrelId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid barrel id"})
			return
		}
		signs,err := db.GetAllBarrelSigns(conn,ctx,intId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"signs": signs})
	}
}


func getBarrelSnapshots(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.barrels.snapshots.handlers")
		defer span.End()
		conn,err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		barrelId := ctx.Param("id")
		intId, err := strconv.Atoi(barrelId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid barrel id"})
			return
		}
		snapshots,err := db.GetAllBarrelSnapshots(conn,ctx,intId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"snapshots": snapshots})
	}
}

func getAllBarrels(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.barrels.all.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		barrels, err := db.GetBarrelsWithCords(conn,ctx)
		if err != nil{
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"total": len(barrels), "barrels": barrels})
	}
}