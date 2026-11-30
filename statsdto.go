package main

type BarrelWithCords struct {
	Id int `json:"id"`
	X  int `json:"x"`
	Y  int `json:"y"`
	Z  int `json:"z"`
}

type SellerShort struct {
	Id           int    `json:"id"`
	Name         string `json:"name"`
	UUID         string `json:"uuid"`
	BarrelsCount int    `json:"barrelsCount"`
}

type ItemWithCount struct {
	Id    int32  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type DatedData[T any] struct {
	Day  string `json:"day"`
	Data []T    `json:"data"`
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