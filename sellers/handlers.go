package sellers

import (
	"blockberg-terminal/db"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getSeller(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "sellers.one.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		sellerId := ctx.Param("id")
		intId, err := strconv.Atoi(sellerId)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid seller id"})
			return
		}
		seller, err := db.GetSellerById(conn, intId, ctx)
		fmt.Println(err)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,seller)
	}
}

func getSellerBarrels(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "sellers.barrels.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		sellerId := ctx.Param("id")
		intId, err := strconv.Atoi(sellerId)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid seller id"})
			return
		}
		signs, err := db.GetBarrelsBySellerId(conn, int32(intId), ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"signs": signs})
	}
}

func getSellersStats(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "sellers.barrels.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)

		stats, err := db.GetSellersStats(conn, ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,stats)
	}
}

func searchSeller(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "seller.search.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		query := ctx.Query("query")
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		sellers, err := db.SearchSellerByName(conn, ctx, query)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, gin.H{
			"sellers": sellers,
		})
	}
}

func getTopSellers(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.sellers.top.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		sellers,err := db.GetTopSellers(conn,ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"sellers": sellers}) 
	}
}
