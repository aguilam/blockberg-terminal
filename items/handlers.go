package items

import (
	"blockberg-terminal/db"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func searchItems(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "items.search.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		query := ctx.Query("query")
		page := ctx.DefaultQuery("page","0")
		pageSize := ctx.DefaultQuery("page_size", "10")
		intPageSize, err := strconv.Atoi(pageSize)
		if err != nil || intPageSize < 1 {
			intPageSize = 10
		}
		intPage, err := strconv.Atoi(page)
		if err != nil || intPage < 1 {
			intPage = 1
		}
		intPageSize = min(intPageSize, 100)
		items, err := db.SearchInItems(conn, ctx, query,intPage,intPageSize)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, items)
	}
}

func getSignsByItem(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")
		intId, err := strconv.Atoi(id)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
			return
		}
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "items.barrels.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		signs, err := db.GetSignsByItem(conn, ctx, intId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, gin.H{
			"signs": signs,
		})
	}
}

func getSnapshotsByItem(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		id := ctx.Param("id")
		intId, err := strconv.Atoi(id)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid item ID"})
			return
		}
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "items.barrels.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		snapshots, err := db.GetSnapshotsByItem(conn, ctx, intId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, gin.H{
			"snapshots": snapshots,
		})
	}
}

func getItemInfoHandler(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		id, err := strconv.Atoi(ctx.Param("id"))
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid seller ID"})
			return
		}
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.items.one.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		item,err := db.GetItemInfo(conn,ctx,id)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,item) 
	}
}


func getTopSellingBarrelItems(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.barrels.items.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		items,err := db.TopSellingBarrelItems(conn,ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"items": items}) 
	}
}

func GetTopStoredItems(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.items.stored.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		items,err := db.TopStoredItems(conn,ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"items": items}) 
	}
}