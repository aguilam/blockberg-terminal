package dto

type Seller struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

type SellerShort struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	UUID         string `json:"uuid"`
	BarrelsCount int    `json:"barrelsCount"`
}
