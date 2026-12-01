package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/telemetry"
	"fmt"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func GetTypes(conn *sqlite.Conn, c *gin.Context) ([]dto.AllTypes, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "types.all.db")
	defer span.End()
	query := `
		SELECT COUNT(item.id),type.id,type.name 
		FROM item_type as type 
		LEFT JOIN item ON type_id = type.id
		GROUP BY type.id;`
	allTypes := []dto.AllTypes{}
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.AllTypes{
				Count: stmt.ColumnInt32(0),
				ID:    stmt.ColumnInt32(1),
				Name:  stmt.ColumnText(2),
			}
			allTypes = append(allTypes, item)
			return nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("Get all types error: %w", err)
	}
	return allTypes, nil
}

func GetItemsByType(conn *sqlite.Conn, typeId int, c *gin.Context) ([]dto.Item, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "type.items.db")
	defer span.End()
	query := `
		SELECT id, name, normalized_name 
		FROM item
		WHERE item.type_id = ?;`
	var type_items []dto.Item
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.Item{
				Id:             stmt.ColumnInt32(0),
				Name:           stmt.ColumnText(1),
				NormalizedName: stmt.ColumnText(2),
			}
			type_items = append(type_items, item)
			return nil
		},
		Args: []any{typeId},
	})
	if err != nil {
		return nil, fmt.Errorf("Get items by type error: %w", err)
	}
	return type_items, nil
}