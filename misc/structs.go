package misc

import "zombiezen.com/go/sqlite/sqlitex"

type HandlerParams struct {
	Pool   *sqlitex.Pool
	Config *AppConfig
}

type AppConfig struct {
	ApiKey   string
	Port     int
	AiKey    string
	AiUrl    string
	AiPrompt string
	AiModel  string
	OtlpUrl string
	IsOnlyAI bool
	IsDebug bool
	IsOneDaySign bool
	XMin     *int
	XMax     *int
	YMin     *int
	YMax     *int
	ZMin     *int
	ZMax     *int
}

type DatedData[T any] struct {
	Day  string `json:"day"`
	Data []T    `json:"data"`
}