package dto

import (
	"time"
)

type BarrelWithCords struct {
	Id int `json:"id"`
	X  int `json:"x"`
	Y  int `json:"y"`
	Z  int `json:"z"`
}

type BarrelWithState struct {
	Id int `json:"id"`
	X  int `json:"x"`
	Y  int `json:"y"`
	Z  int `json:"z"`
	State int `json:"state"`
}

type BarrelInfo struct {
	Id            int           `json:"id"`
	BarrelText    string        `json:"barrelText"`
	Name          string        `json:"name"`
	Seller        string        `json:"seller"`
	Price         int           `json:"price"`
	Quantity      int           `json:"quantity"`
	BenefitRatio  float32       `json:"benefitRatio"`
	X             int           `json:"x"`
	Y             int           `json:"y"`
	Z             int           `json:"z"`
	RecordDate    time.Time     `json:"recordDate"`
	ItemsSnapshot ItemsSnapshot `json:"barrelItems"`
}
