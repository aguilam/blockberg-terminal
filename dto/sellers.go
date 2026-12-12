package dto

type Seller struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

type SellerSearchResponse struct {
	Sellers []Seller `json:"sellers"`
	Total   int      `json:"total"`
	Limit   int      `json:"limit"`
	Page    int      `json:"page"`
}

type SellerInfo struct {
	Id                  int32                     `json:"id"`
	Name                string                    `json:"name"`
	UUID                string                    `json:"uuid"`
	CurrentBarrelsCount int                       `json:"currentBarrelsCount"`
	Barrels             []BarrelItemWithoutSeller `json:"barrels"`
	BarrelsCount        []SignsInfo               `json:"barrelsCount"`
}

type SellerShort struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	UUID         string `json:"uuid"`
	BarrelsCount int    `json:"barrelsCount"`
}

type SellersStats struct {
	SellersCount       int `json:"sellersCount"`
	ActiveSellersCount int `json:"activeSellers"`
}