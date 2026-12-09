package dto

import (
	"time"
)

type NewBarrelPost struct {
	X       *int   `json:"x" binding:"required"`
	Y       *int   `json:"y" binding:"required"`
	Z       *int   `json:"z" binding:"required"`
	Message string `json:"message" binding:"required"`
}

type BarrelItem struct {
	Id           int32   `json:"id"`
	Item         Item    `json:"item"`
	Quantity     int32   `json:"quantity"`
	Price        int32   `json:"price"`
	BenefitRatio float32 `json:"benefitRatio"`
	RecordDate   string  `json:"recordDate"`
}

type BarrelItemFullInfo struct {
	Id             int       `json:"id"`
	Item           Item    	 `json:"item"`
	Seller         Seller    `json:"seller"`
	Price          int       `json:"price"`
	Quantity       int       `json:"quantity"`
	Message 	   string `json:"message"`
	Barrel BarrelWithCords 	 `json:"barrel"`
	BenefitRatio   float32   `json:"benefitRatio"`
	Snapshot *ItemsSnapshot       `json:"snapshot"`
	RecordDate     time.Time `json:"recordDate"`
}

type BarrelItemFull struct {
	Id             int       `json:"id"`
	Item           Item    	 `json:"item"`
	Seller         Seller    `json:"seller"`
	Price          int       `json:"price"`
	Quantity       int       `json:"quantity"`
	Barrel BarrelWithCords 	 `json:"barrel"`
	BenefitRatio   float32   `json:"benefitRatio"`
	SnapshotsCount int       `json:"snapshotsCount"`
	RecordDate     time.Time `json:"recordDate"`
}

type BarrelItemWithoutSeller struct {
	Id             int       `json:"id"`
	Item           Item    	 `json:"item"`
	Price          int       `json:"price"`
	Quantity       int       `json:"quantity"`
	Barrel BarrelWithCords 	 `json:"barrel"`
	BenefitRatio   float32   `json:"benefitRatio"`
	SnapshotsCount int       `json:"snapshotsCount"`
	RecordDate     time.Time `json:"recordDate"`
}

type BarrelItemWithoutBarrel struct {
	Id             int       `json:"id"`
	Item           Item    	 `json:"item"`
	Seller         Seller    `json:"seller"`
	Price          int       `json:"price"`
	Quantity       int       `json:"quantity"`
	BenefitRatio   float32   `json:"benefitRatio"`
	SnapshotsCount int       `json:"snapshotsCount"`
	RecordDate     time.Time `json:"recordDate"`
}

type BarrelItemWithoutItem struct {
	Id             int       `json:"id"`
	Seller         Seller    `json:"seller"`
	Price          int       `json:"price"`
	Quantity       int       `json:"quantity"`
	BenefitRatio   float32   `json:"benefitRatio"`
	SnapshotsCount int       `json:"snapshotsCount"`
	Barrel BarrelWithCords 	 `json:"barrel"`
	RecordDate     time.Time `json:"recordDate"`
}

type BarrelItemResponse struct {
	Barrels []BarrelItemFull `json:"barrels"`
	Total   int              `json:"total"`
	Page    int              `json:"page"`
	Limit   int              `json:"limit"`
}

type RecognizedBarrelItem struct {
	SellerName string 
    ItemName string
    BenefitRatio float64
    Quantity int
    Price int 
	TypeName string
}

type AddBarrelStruct struct {
	ItemId *int32
	BarrelId *int
	SellerId *int32
	Quantity int
	Price int
	BenefitRatio float64
	BarrelText string
}
