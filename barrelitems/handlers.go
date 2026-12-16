package barrelitems

import (
	"blockberg-terminal/ai"
	"blockberg-terminal/db"
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"context"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

func getSigns(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "signs.search.handlers")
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
		response, err := db.GetBarrelItemsByQuery(conn, query, intPage, intPageSize, ctx)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200, response)
	}
}

func getSign(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "signs.get.handlers")
		defer span.End()
		conn,err := pool.Take(ctx.Request.Context())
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
		sign,err := db.GetSign(conn,ctx,intId)
		if err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		if sign == nil {
			ctx.JSON(http.StatusNotFound, gin.H{"error": "Signs not found"})
			return
		}
		ctx.JSON(200,&sign)
	}
}

func postSigns(args *misc.HandlerParams) func(*gin.Context) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		config := args.Config
		_, span := telemetry.HTracer.Start(ctx.Request.Context(), "signs.post.handlers")
		defer span.End()
		auth := ctx.GetHeader("Authorization")
		expected := "Bearer " + config.ApiKey
		if config.ApiKey != "" && auth != expected {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			return
		}
		var request []dto.NewBarrelPost
		if err := ctx.ShouldBindJSON(&request); err != nil {
			ctx.Error(err)
			ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		telemetry.RecordsReceived.Add(ctx, int64(len(request)))
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx.Request.Context()), 5*time.Minute)
		defer cancel()
		conn, err := pool.Take(dbCtx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		var newBarrels []dto.AddBarrelStruct
		var success, aiRecognize, failed, skipped int64
		for _, barrel := range request {
			if misc.CheckInCoords(*barrel.X, config.XMin, config.XMax) ||
			misc.CheckInCoords(*barrel.Y, config.YMin, config.YMax) ||
			misc.CheckInCoords(*barrel.Z, config.ZMin, config.ZMax) {
				skipped++
				continue
			}

			barrelId, err := db.GetOrCreateBarrel(conn, *barrel.X, *barrel.Y, *barrel.Z, ctx)
			if err != nil {
				failed++
				ctx.Error(err)
				continue
			}
			if config.IsOneDaySign {
				isExists, err := db.SignExistsToday(conn,ctx,*barrelId)
				if err != nil {
					failed++
					ctx.Error(err)
					continue
				}
				if isExists {
					skipped++
					continue
				}
			}

			recognizedBarrel := &dto.RecognizedBarrelItem{}
			splittedMessage := strings.Split(barrel.Message, "\n")
			if config.IsOnlyAI {
				recBarrel, err := ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, nil)
				if err != nil {
					ctx.Error(err)
					failed++
					continue
				}
				recognizedBarrel = recBarrel
				aiRecognize++
				goto adding
			}
			if len(splittedMessage) == 3 {
				recognizedBarrel.ItemName = splittedMessage[0]
				benefitParts := strings.Split(strings.ReplaceAll(splittedMessage[1], " ", ""), "-")
				if len(benefitParts) != 2 {
					newBarrel, err := ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, nil)
					if newBarrel == nil {
						failed++
						continue
					}
					if err != nil {
						ctx.Error(err)
						failed++
						continue
					}
					recognizedBarrel = newBarrel
					aiRecognize++
					goto adding
				}
				recognizedBarrel.SellerName = splittedMessage[2]
				re := regexp.MustCompile("[^0-9]")
				quantity, err := strconv.ParseInt(re.ReplaceAllString(benefitParts[0], ""), 10, 32)
				if err != nil {
					recognizedBarrel, err = ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, err)
					if err != nil {
						ctx.Error(err)
						failed++
						continue
					}
					aiRecognize++
					goto adding
				}
				recognizedBarrel.Quantity = int(quantity)
				price, err := strconv.ParseInt(re.ReplaceAllString(benefitParts[1], ""), 10, 32)
				if err != nil {
					recognizedBarrel, err = ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, err)
					if err != nil {
						ctx.Error(err)
						failed++
						continue
					}
					aiRecognize++
					goto adding
				}
				recognizedBarrel.Price = int(price)
				recognizedBarrel.BenefitRatio = float64(recognizedBarrel.Quantity) / float64(recognizedBarrel.Price)
			} else if len(splittedMessage) == 4 {
				recognizedBarrel.ItemName = splittedMessage[0] + " " + splittedMessage[1]
				benefitParts := strings.Split(strings.ReplaceAll(splittedMessage[2], " ", ""), "-")
				if len(benefitParts) != 2 {
					newBarrel, err := ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, nil)
					if newBarrel == nil {
						failed++
						continue
					}
					if err != nil {
						ctx.Error(err)
						failed++
						continue
					}
					recognizedBarrel = newBarrel
					aiRecognize++
					goto adding
				}
				recognizedBarrel.SellerName = splittedMessage[3]
				re := regexp.MustCompile("[^0-9]")
				quantity, err := strconv.ParseInt(re.ReplaceAllString(benefitParts[0], ""), 10, 32)
				if err != nil {
					recognizedBarrel, err = ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, err)
					if err != nil {
						ctx.Error(err)
						failed++
						continue
					}
					aiRecognize++
					goto adding
				}
				recognizedBarrel.Quantity = int(quantity)
				price, err := strconv.ParseInt(re.ReplaceAllString(benefitParts[1], ""), 10, 32)
				if err != nil {
					recognizedBarrel, err = ai.AiFallbackRecognizeBarrel(barrel.Message, config.AiKey, config.AiUrl, config.AiModel, config.AiPrompt, err)
					if err != nil {
						ctx.Error(err)
						failed++
						continue
					}
					aiRecognize++
					goto adding
				}
				recognizedBarrel.Price = int(price)
				recognizedBarrel.BenefitRatio = float64(recognizedBarrel.Quantity) / float64(recognizedBarrel.Price)
			} else if config.AiKey != "" && config.AiUrl != "" && config.AiModel != "" {
				barrel, err := ai.AiBarrelRecognition(config.AiKey, config.AiUrl, config.AiModel, barrel.Message, config.AiPrompt)
				if err != nil {
					ctx.Error(err)
					failed++
					continue
				}
				recognizedBarrel = barrel
				aiRecognize++
			}
		adding:
			if recognizedBarrel == nil {
				failed++
				continue
			}
			sellerId, err := db.GetOrCreateSeller(conn, recognizedBarrel.SellerName, ctx)
			itemId, err := db.GetOrCreateItem(conn, recognizedBarrel.ItemName, ctx,nil)
			if err != nil {
				ctx.Error(err)
				failed++
				continue
			}
			newBarrels = append(newBarrels, dto.AddBarrelStruct{ItemId: itemId, SellerId: sellerId, BarrelId: barrelId, BarrelText: barrel.Message, Quantity: recognizedBarrel.Quantity, Price: recognizedBarrel.Price, BenefitRatio: recognizedBarrel.BenefitRatio})
			success++
		}
		err = db.CreateBarrelItems(conn, newBarrels, ctx)
		if err != nil {
			ctx.Error(err)
		}

		telemetry.RecordsProcessed.Add(ctx, int64(skipped),
			metric.WithAttributes(attribute.String("result", "skipped")),
		)

		telemetry.RecordsProcessed.Add(ctx, int64(success),
			metric.WithAttributes(attribute.String("result", "success")),
		)

		telemetry.RecordsProcessed.Add(ctx, int64(aiRecognize),
			metric.WithAttributes(attribute.String("result", "aiRecognize")),
		)

		telemetry.RecordsProcessed.Add(ctx, int64(failed),
			metric.WithAttributes(attribute.String("result", "failed")),
		)
		ctx.JSON(200, gin.H{
			"status": "success",
		})
	}
}

func getBarrelsMaxPrices(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.barrels.prices.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		barrels,err := db.GetBarrelsMaxPrices(conn,ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"barrels": barrels}) 
	}
}

func getBarrelsMaxBenefit(args *misc.HandlerParams) (func(*gin.Context)) {
	return func(ctx *gin.Context) {
		pool := args.Pool
		_,span := telemetry.HTracer.Start(ctx.Request.Context(),"stats.barrels.benefits.handlers")
		defer span.End()
		conn, err := pool.Take(ctx.Request.Context())
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		defer pool.Put(conn)
		
		barrels,err := db.GetBarrelsMaxBenefit(conn,ctx)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError,gin.H{"error": "Internal error"})
			return
		}
		ctx.JSON(200,gin.H{"barrels": barrels}) 
	}
}