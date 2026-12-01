package barrels

import (
	"blockberg-terminal/db"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func getBarrels(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "barrels.search.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		query := ctx.Query("query")
		page := ctx.Query("page")
		pageSize := ctx.DefaultQuery("page_size", "10")
		if strings.TrimSpace(query) == "" {
			ctx.JSON(400, gin.H{"error": "query is required"})
			return
		}
		intPageSize, err := strconv.Atoi(pageSize)
		if err != nil || intPageSize < 1 {
			intPageSize = 10
		}
		intPage, err := strconv.Atoi(page)
		if err != nil || intPage < 1 {
			intPage = 1
		}
		intPageSize = min(intPageSize, 100)
		response, err := db.GetBarrelItemsByQuery(conn, query, intPage, intPageSize, ctx)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, response)
	}
}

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