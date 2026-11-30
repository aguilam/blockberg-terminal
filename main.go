package main

import (
	"blockberg-terminal/telemetry"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)
const unsetCoord = 65531
func main() {
  apiKey := flag.String("api-key","","Key used for add new storages. If not set, anyone can add new storages")
  port := flag.Int("port",8080,"Server port")
  aiKey := flag.String("ai-key","","AI provider API key")
  aiUrl := flag.String("ai-url","","AI provider base url")
  aiPrompt := flag.String("ai-prompt","","Replace base prompt for ai recognition")
  aiModel := flag.String("ai-model","","Selected AI model name")
  xMin := flag.Int("x-min",unsetCoord,"")
  xMax := flag.Int("x-max",unsetCoord,"")
  yMin := flag.Int("y-min",unsetCoord,"")
  yMax := flag.Int("y-max",unsetCoord,"")
  zMin := flag.Int("z-min",unsetCoord,"")
  zMax := flag.Int("z-max",unsetCoord,"")
  isOnlyAI := flag.Bool("only-ai",false,"")
  flag.Parse()
  prompt := defaultPrompt
  if *aiPrompt != "" {
    prompt = *aiPrompt
  }

  xMin = nilCordFlag(xMin)
  xMax = nilCordFlag(xMax)
  yMin = nilCordFlag(yMin)
  yMax = nilCordFlag(yMax)
  zMin = nilCordFlag(zMin)
  zMax = nilCordFlag(zMax)
  appConfig := AppConfig{
    ApiKey: *apiKey,Port: *port,
    AiKey: *aiKey,AiUrl: *aiUrl,AiPrompt: prompt,AiModel: *aiModel, IsOnlyAI: *isOnlyAI,
    XMin: xMin,XMax: xMax,YMin: yMin,YMax: yMax,ZMin: zMin,ZMax: zMax,
  }
  ctx := context.Background()

  shutdown, err := telemetry.Setup(
      ctx,
      "blockberg-terminal",
      "localhost:5317",
  )
  if err != nil {
      log.Fatal(err)
  }
  telemetry.InitMetrics()
  defer func() {
      ctx, cancel := context.WithTimeout(
          context.Background(),
          5*time.Second,
      )
      defer cancel()

      if err := shutdown(ctx); err != nil {
          log.Printf("Telemetry shutdown error: %v", err)
      }
  }()
  router := gin.New()

  router.Use(gin.Logger())
  router.Use(gin.Recovery())
  router.Use(func(ctx *gin.Context) {
    ctx.Next()

    for _, err := range ctx.Errors {
        log.Println("ERROR:", err.Err)
    }
  })
  router.Use(otelgin.Middleware("blockberg-terminal"))
  pool,err := InitDB("sqlite.db")
  if err != nil {
    panic("failed to connect database: " + err.Error())
  }
  params := HandlerParams{pool: pool,config: &appConfig}
  router.GET("/ping", ping)

  router.GET("/items",searchItems(&params))
  
  router.GET("/items/:id",getItemInfoHandler(&params))

  router.GET("/snapshots",getSnapshots(&params))

  router.GET("/types",getAllTypes(&params))

  router.GET("/types/:id",getType(&params))

  router.GET("/barrels",getBarrels(&params))

  router.GET("/barrels/:id",getBarrel(&params))

  router.GET("/barrels/:id/items",getBarrelItems(&params))
  
  router.GET("/seller/",searchSeller(&params))

  router.GET("/seller/:id",getSeller(&params))

  router.POST("/barrels/items",postBarrelItems(&params))

  router.POST("/barrels",postBarrels(&params))

  router.GET("/stats/barrels",GetAllBarrels(&params))

  router.GET("/stats/sellers/top",GetTopSellers(&params))

  router.GET("/stats/items/stored",GetTopStoredItems(&params))

  router.GET("/stats/items/barrels",GetTopSellingBarrelItems(&params))

  router.GET("/stats/items/price",GetBarrelsMaxPrices(&params))

  router.GET("/stats/items/benefit",GetBarrelsMaxBenefit(&params))

  addr := fmt.Sprintf("127.0.0.1:%d", *port)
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