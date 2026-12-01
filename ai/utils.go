package ai

import (
	"blockberg-terminal/dto"
	"encoding/json"

	"github.com/invopop/jsonschema"
)

func generateSchema[T any]() map[string]any {
	reflector := jsonschema.Reflector{
		AllowAdditionalProperties: false,
		DoNotReference:            true,
	}
	var v T
	schema := reflector.Reflect(v)

	data, _ := json.Marshal(schema)
	var result map[string]any
	json.Unmarshal(data, &result)
	return result
}

var RecognizedBarrelSchema = generateSchema[AiRecognizedBarrelItem]()

func AiFallbackRecognizeBarrel(message string, aiKey string, aiUrl string, aiModel string, prompt string,oldErr error) (*dto.RecognizedBarrelItem, error) {
    if aiKey == "" || aiUrl == "" || aiModel == "" {
        return nil, oldErr
    }

    return AiBarrelRecognition(aiKey, aiUrl, aiModel, message, prompt)
}