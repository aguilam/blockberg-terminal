package main

import (
	"blockberg-terminal/barrelitems"
	"blockberg-terminal/barrels"
	"blockberg-terminal/items"
	"blockberg-terminal/misc"
	"blockberg-terminal/sellers"
	"blockberg-terminal/snapshots"
	"blockberg-terminal/telemetry"
	"blockberg-terminal/types"
	"context"
	"fmt"
	"log"
	"net"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)
const unsetCoord = 65531
func main() {
  appConfig := initConfig()
  ctx := context.Background()
  if appConfig.OtlpUrl != "" {
    shutdown, err := telemetry.Setup(
      ctx,
      "blockberg-terminal",
      appConfig.OtlpUrl,
    )
    if err != nil {
        log.Fatal(err)
    }
    defer telemetry.ShutdownTelemetry(shutdown)
  }
  
  if appConfig.IsDebug {
    gin.SetMode(gin.DebugMode)
  } else {
    gin.SetMode(gin.ReleaseMode)
  }

  telemetry.InitMetrics()
  
  router := gin.New()
  
  if appConfig.IsDebug {
    router.Use(gin.Logger())
  }
  
  router.Use(gin.Recovery())
  router.Use(func(ctx *gin.Context) {
    ctx.Next()

    for _, err := range ctx.Errors {
        log.Println("ERROR:", err.Err)
    }
  })
  if appConfig.OtlpUrl != "" {
    router.Use(otelgin.Middleware("blockberg-terminal"))
  }
  pool,err := InitDB("sqlite.db")
  if err != nil {
    panic("failed to connect database: " + err.Error())
  }
  params := misc.HandlerParams{Pool: pool, Config: &appConfig}

  router.GET("/ping", misc.Ping)

  barrels.RegisterBarrelsRoutes(router,&params)

  sellers.RegisterSellersRoutes(router,&params)

  barrelitems.RegisterSignsRoutes(router,&params)

  types.RegisterTypesRoutes(router,&params)

  items.RegisterItemsRoutes(router,&params)

  snapshots.RegisterSnapshotsRoutes(router,&params)

  addr := fmt.Sprintf("127.0.0.1:%d", appConfig.Port)
  listener, err := net.Listen("tcp", addr)
  if err != nil {
		log.Fatalf("Failed to bind port: %v", err)
	}

  actualAddr := listener.Addr().String()
  fmt.Printf("SERVER_READY:%s\n", actualAddr)
  if err := router.RunListener(listener); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}