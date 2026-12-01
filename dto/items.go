package dto

type Item struct {
	Id             int32  `json:"id"`
	Name           string `json:"name"`
	NormalizedName string `json:"normalizedName"`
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
type ItemInfo struct {
	Id        int         `json:"id"`
	Name      string      `json:"name"`
	PriceInfo []ItemPrice `json:"priceInfo"`
}