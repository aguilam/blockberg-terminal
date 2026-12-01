package ai

import (
	"blockberg-terminal/dto"
	"context"
	"encoding/json"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)


func AiBarrelRecognition(apiKey string, baseUrl string, model string, message string, prompt string) (*dto.RecognizedBarrelItem, error) {
	ctx := context.Background()
	client := openai.NewClient(option.WithBaseURL(baseUrl),option.WithAPIKey(apiKey))
	resp, err := client.Responses.New(ctx,responses.ResponseNewParams{
			Instructions: openai.String(prompt),
			Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(message)},
			Model: model,
			Text: responses.ResponseTextConfigParam{
				Format: responses.ResponseFormatTextConfigParamOfJSONSchema(
					"barrel_item",
					RecognizedBarrelSchema,
				),
			},
		},
	)
	if err != nil {
		return nil, err
	}
	var recognizedBarrel AiRecognizedBarrelItem
	err = json.Unmarshal([]byte(resp.OutputText()),&recognizedBarrel)
	if err != nil {
		return nil,err
	}
  var benefitRation float64
  if recognizedBarrel.Price > 0 {
    benefitRation = float64(recognizedBarrel.Quantity) / float64(recognizedBarrel.Price)
  } else {
    benefitRation = float64(recognizedBarrel.Quantity)
  }
	return &dto.RecognizedBarrelItem{
		SellerName: recognizedBarrel.SellerName,
		ItemName: recognizedBarrel.ItemName,
		BenefitRatio: benefitRation,
		Quantity: int(recognizedBarrel.Quantity),
		Price: int(recognizedBarrel.Price),
		TypeName: recognizedBarrel.TypeName,
	},nil
}