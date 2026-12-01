package types

import (
	"blockberg-terminal/db"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getAllTypes(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "types.all.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		items_types, err := db.GetTypes(conn, ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, gin.H{
			"types": items_types,
		})
	}
}

func getType(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "types.one.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		typeId := ctx.Param("id")
		intType, err := strconv.Atoi(typeId)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid type id"})
			return
		}
		items, err := db.GetItemsByType(conn, intType, ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, gin.H{
			"items": items,
		})
	}
}