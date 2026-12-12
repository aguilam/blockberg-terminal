package dto

import "time"

type ItemInBarrel struct {
	Name     string `json:"name" binding:"required"`
	Quantity int32  `json:"quantity" binding:"required"`
	MinecraftId string `json:"minecraftId" binding:"required"`
}

type DBItemInBarrel struct {
	Id         *int32
	ItemId     int32
	SnapshotId int
	Quantity   int32
}

type SnapshotPost struct {
	X     *int           `json:"x" binding:"required"`
	Y     *int           `json:"y" binding:"required"`
	Z     *int           `json:"z" binding:"required"`
	Items []ItemInBarrel `json:"items" binding:"required"`
}

type ItemsSnapshot struct {
	Id         int            `json:"id"`
	Barrel BarrelWithCords `json:"barrel"`
	Items      []ItemInBarrel `json:"items"`
	RecordDate time.Time      `json:"recordDate"`
}

type PaginatedSnapshotSearchResponse struct {
	Items []ItemsSnapshot `json:"items"`
	Total   int              `json:"total"`
	Page    int              `json:"page"`
	Limit   int              `json:"limit"`
}