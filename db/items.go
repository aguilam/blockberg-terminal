package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func SearchInItems(conn *sqlite.Conn, c *gin.Context, itemName string) ([]dto.Item, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "items.all.db")
	defer span.End()
	query := `SELECT id, name FROM item WHERE normalized_name LIKE '%' || ? || '%'`
	normalizedName := misc.NormalizeString(itemName)
	var items []dto.Item
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			items = append(items, dto.Item{Id: stmt.ColumnInt32(0), Name: stmt.ColumnText(1)})
			return nil
		},
		Args: []any{normalizedName},
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func GetOrCreateItem(conn *sqlite.Conn, itemName string, c *gin.Context) (*int32, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"item.get_or_create.db")
	defer span.End()
    normalizedName := misc.NormalizeString(itemName)
    var id int32
    var found bool

    selectQuery := `
		SELECT id, name, normalized_name 
		FROM item 
		WHERE normalized_name = ?;`
    err := sqlitex.Execute(conn, selectQuery, &sqlitex.ExecOptions{
        Args: []any{normalizedName},
        ResultFunc: func(stmt *sqlite.Stmt) error {
        	id = stmt.ColumnInt32(0)
            found = true
            return nil
        },
    })
	if found {
        return &id, nil
    }

    if err != nil {
        return nil, err
    }

    insertQuery := `
		INSERT INTO item (name, normalized_name) 
		VALUES (?, ?) 
		RETURNING id, name, normalized_name;`
	formatedName := misc.FormatString(itemName)
    err = sqlitex.Execute(conn, insertQuery, &sqlitex.ExecOptions{
        Args: []any{formatedName, normalizedName},
        ResultFunc: func(stmt *sqlite.Stmt) error {
            id = stmt.ColumnInt32(0)
            return nil
        },
    })
    if err != nil {
        return nil, err
    }

    return &id, nil
}

func GetItemInfo(conn *sqlite.Conn, c *gin.Context, itemId int) (*dto.ItemInfo,error){
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.item.info.db")
	defer span.End()
	query := `SELECT 
			item.id, item.name,date(b_i.record_date) as day,
			MIN(b_i.price), AVG(b_i.price), MAX(b_i.price)
		FROM item 
		JOIN barrel_item as b_i ON b_i.item_id = item.id 
		WHERE item.id = ? 
		GROUP BY b_i.item_id, date(b_i.record_date)
	`
	var item dto.ItemInfo
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item.Id = stmt.ColumnInt(0)
			item.Name = stmt.ColumnText(1)
			price := dto.ItemPrice{Day: stmt.ColumnText(2),Min: stmt.ColumnFloat(3),Average: stmt.ColumnFloat(4),Max: stmt.ColumnFloat(5)}
			item.PriceInfo = append(item.PriceInfo, price)
			return nil
		},
		Args: []any{itemId},
	})
	if err != nil {
		return nil,err
	}
	return &item, err
}

func TopSellingBarrelItems(conn *sqlite.Conn,c *gin.Context) ([]misc.DatedData[dto.ItemWithCount],error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.barrels.items.db")
	defer span.End()
	query := `WITH daily AS (
		    SELECT 
		        item.id,
				item.name,
		        COUNT(barrel_item.id) AS barrels_count,
		        date(barrel_item.record_date) as day
		    FROM barrel_item 
		    JOIN item ON barrel_item.item_id = item.id
		    GROUP BY date(barrel_item.record_date), item.id
		),
		ranked AS (
		    SELECT *,
		        ROW_NUMBER() OVER (
		            PARTITION BY day 
		            ORDER BY barrels_count DESC,id
		        ) as position
		    FROM daily
		)
		SELECT *
		FROM ranked
		WHERE position <= 5
		ORDER BY day, position
		`
	var result []misc.DatedData[dto.ItemWithCount]
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.ItemWithCount{
				Id: stmt.ColumnInt32(0),
				Name: stmt.ColumnText(1),
				Count: stmt.ColumnInt(2),
			}
			day := stmt.ColumnText(3)
			if len(result) == 0 || result[len(result)-1].Day != day {
				result = append(result, misc.DatedData[dto.ItemWithCount]{
					Day:day,
					Data: []dto.ItemWithCount{},
				})
			}
			result[len(result)-1].Data = append(result[len(result)-1].Data, item)
			return nil
		},
	})
	if err != nil {
	return nil,err
	}
	return result,nil
}

func TopStoredItems(conn *sqlite.Conn,c *gin.Context) ([]misc.DatedData[dto.ItemWithCount],error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.items.stored.db")
	defer span.End()
	query := `WITH daily AS (
		    SELECT 
		        item.id,
				item.name,
		        SUM(item_in_barrel.quantity) AS item_count,
		        date(storage_snapshot.record_date) AS day
		    FROM item_in_barrel 
		    JOIN item ON item_in_barrel.item_id = item.id
		    LEFT JOIN storage_snapshot ON storage_snapshot.id = item_in_barrel.snapshot_id
		    GROUP BY date(storage_snapshot.record_date),item.id
		),
		ranked AS (
		    SELECT *,
		        ROW_NUMBER() OVER (
		            PARTITION BY day 
		            ORDER BY item_count DESC,id
		        ) AS position
		    FROM daily
		)
		SELECT *
		FROM ranked
		WHERE position <= 5
		ORDER BY day, position
		`
	var result []misc.DatedData[dto.ItemWithCount]
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.ItemWithCount{
				Id: stmt.ColumnInt32(0),
				Name: stmt.ColumnText(1),
				Count: stmt.ColumnInt(2),
			}
			day := stmt.ColumnText(3)
			if len(result) == 0 || result[len(result)-1].Day != day {
				result = append(result, misc.DatedData[dto.ItemWithCount]{
					Day:day,
					Data: []dto.ItemWithCount{},
				})
			}
			result[len(result)-1].Data = append(result[len(result)-1].Data, item)
			return nil
		},
	})
	if err != nil {
	return nil,err
	}
	return result,nil
}