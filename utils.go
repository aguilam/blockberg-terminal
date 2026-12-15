package main

import (
	"blockberg-terminal/ai"
	"blockberg-terminal/misc"
	"flag"
	"fmt"
	"os"
)

func nilCordFlag(intFlag *int) *int {
	if intFlag == nil || *intFlag == unsetCoord{
		return nil
	}
	return intFlag
}

func initConfig() misc.AppConfig {
	apiKey := flag.String("api-key","","Key used for add new storages. If not set, anyone can add new storages")
	port := flag.Int("port",8080,"Server port")
	aiKey := flag.String("ai-key","","AI provider API key")
	aiUrl := flag.String("ai-url","","AI provider base url")
	aiPrompt := flag.String("ai-prompt","","Replace base prompt for ai recognition")
	aiModel := flag.String("ai-model","","Selected AI model name")
	otlpUrl := flag.String("otlp","","OTLP url")
	xMin := flag.Int("x-min",unsetCoord,"")
	xMax := flag.Int("x-max",unsetCoord,"")
	yMin := flag.Int("y-min",unsetCoord,"")
	yMax := flag.Int("y-max",unsetCoord,"")
	zMin := flag.Int("z-min",unsetCoord,"")
	zMax := flag.Int("z-max",unsetCoord,"")
	isOnlyAI := flag.Bool("only-ai",false,"")
	isDebug := flag.Bool("debug",false,"")
	isOneDaySign := flag.Bool("one-sign",false,"One sign write in day")
	flag.Parse()
	prompt := ai.DefaultPrompt
	if *aiPrompt != "" {
		newPrompt, err := os.ReadFile(*aiPrompt)
		if err == nil {
			prompt = string(newPrompt)
		} else {
			fmt.Println(err)
		}
	  	
	}
	xMin = nilCordFlag(xMin)
	xMax = nilCordFlag(xMax)
	yMin = nilCordFlag(yMin)
	yMax = nilCordFlag(yMax)
	zMin = nilCordFlag(zMin)
	zMax = nilCordFlag(zMax)
	return misc.AppConfig{
	  ApiKey: *apiKey,Port: *port,
	  AiKey: *aiKey,AiUrl: *aiUrl,AiPrompt: prompt,AiModel: *aiModel, IsOnlyAI: *isOnlyAI,
	  IsOneDaySign: *isOneDaySign,
	  XMin: xMin,XMax: xMax,YMin: yMin,YMax: yMax,ZMin: zMin,ZMax: zMax,OtlpUrl: *otlpUrl,IsDebug: *isDebug,
	}
}