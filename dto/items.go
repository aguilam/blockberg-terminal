package dto

type Item struct {
	Id          int32  `json:"id"`
	Name        string `json:"name"`
	MinecraftId string `json:"minecraftId"`
}

type ItemSearchResponse struct {
	Items []Item `json:"items"`
	Total int    `json:"total"`
	Limit int    `json:"limit"`
	Page  int    `json:"page"`
}

type ItemWithCount struct {
	Id    int32  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type ItemPrice struct {
	Day     string  `json:"day"`
	Min     float64 `json:"min"`
	Average float64 `json:"average"`
	Max     float64 `json:"max"`
}

type StoredInfo struct {
	Day      string `json:"day"`
	Quantity int    `json:"quantity"`
}

type SignsInfo struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type ItemStats struct {
	Id          int          `json:"id"`
	Name        string       `json:"name"`
	MinecraftId string       `json:"minecraftId"`
	PriceInfo   []ItemPrice  `json:"priceInfo"`
	StoredInfo  []StoredInfo `json:"storedInfo"`
	SignsInfo   []SignsInfo  `json:"signsInfo"`
}