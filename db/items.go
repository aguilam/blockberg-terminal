package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func SearchInItems(conn *sqlite.Conn, c *gin.Context, itemName string,page int, pageSize int) (*dto.ItemSearchResponse, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "items.all.db")
	defer span.End()
	offset := (page - 1) * pageSize
	query := `SELECT 
		id, name,minecraft_id 
		FROM item 
		WHERE normalized_name LIKE '%' || ? || '%'
		LIMIT ?
		OFFSET ?`
	normalizedName := misc.NormalizeString(itemName)
	var items []dto.Item
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			items = append(items, dto.Item{Id: stmt.ColumnInt32(0), Name: stmt.ColumnText(1),MinecraftId: stmt.ColumnText(2)})
			return nil
		},
		Args: []any{normalizedName,pageSize,offset},
	})
	if err != nil {
		return nil, err
	}
	query = `SELECT COUNT(*)
		FROM item 
		WHERE normalized_name LIKE '%' || ? || '%'`
	var total int
	err = sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			total = stmt.ColumnInt(0)
			return nil
		},
		Args: []any{normalizedName},
	})
	if err != nil {
		return nil, err
	}
	return &dto.ItemSearchResponse{Items: items,Limit: pageSize,Total: total,Page: page}, nil
}

func GetSignsByItem(conn *sqlite.Conn, c *gin.Context, itemId int) ([]dto.BarrelItemWithoutItem, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "items.all.db")
	defer span.End()
	query := `SELECT 
		b_i.id, price,quantity,b_i.benefit_ratio,b_i.record_date,
		seller.id,seller.username,seller.minecraft_uuid,
		barrel.id,barrel.x,barrel.y,barrel.z
		FROM barrel_item AS b_i
		JOIN seller ON seller.id = b_i.seller_id
		JOIN barrel ON barrel.id = b_i.barrel_id
		WHERE b_i.item_id = ?
		ORDER BY b_i.benefit_ratio`
	var items []dto.BarrelItemWithoutItem
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			recordDate, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(4))
			items = append(items, dto.BarrelItemWithoutItem{
				Id: stmt.ColumnInt(0), Price: stmt.ColumnInt(1),Quantity: stmt.ColumnInt(2),BenefitRatio: float32(stmt.ColumnFloat(3)),RecordDate: recordDate,
				Seller: dto.Seller{Id: stmt.ColumnInt32(5),Name: stmt.ColumnText(6),UUID: stmt.ColumnText(7)},
				Barrel: dto.BarrelWithCords{Id: stmt.ColumnInt(8),X: stmt.ColumnInt(9),Y: stmt.ColumnInt(10),Z: stmt.ColumnInt(11)},
			})
			return nil
		},
		Args: []any{itemId},
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func GetSnapshotsByItem(conn *sqlite.Conn, c *gin.Context, itemId int) ([]dto.ItemsSnapshot, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "items.all.db")
	defer span.End()
	query := `SELECT 		        
			snap.record_date,
			barrel.id,
			barrel.x,
			barrel.y,
			barrel.z,
			(
				SELECT json_group_array(
					json_object('name', sub_i.name, 'quantity', sub_ib.quantity,'minecraftId',sub_i.minecraft_id)
				)
				FROM item_in_barrel AS sub_ib
				JOIN item AS sub_i ON sub_i.id = sub_ib.item_id
				WHERE sub_ib.snapshot_id = snap.id
			) AS items
		FROM storage_snapshot as snap
		JOIN barrel ON barrel.id = snap.barrel_id
		WHERE EXISTS (
			SELECT 1
			FROM item_in_barrel AS check_ib
			WHERE check_ib.snapshot_id = snap.id
			  AND check_ib.item_id = ?
		)
		ORDER BY snap.record_date`
	var snapshots []dto.ItemsSnapshot
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			record_date, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(0))
			itemsRaw := stmt.ColumnText(5)
			var items []dto.ItemInBarrel
			if itemsRaw != "" {
				if err := json.Unmarshal([]byte(itemsRaw), &items); err != nil {
					return err
				}
			}
			snapshot := dto.ItemsSnapshot{
				Items: items,
				Barrel: dto.BarrelWithCords{
					Id: stmt.ColumnInt(1),
					X: stmt.ColumnInt(2),
					Y: stmt.ColumnInt(3),
					Z: stmt.ColumnInt(4),
				},
				RecordDate: record_date,
			}
			snapshots = append(snapshots,snapshot)
			return nil
		},
		Args: []any{itemId},
	})
	if err != nil {
		return nil, err
	}
	return snapshots, nil
}

func GetOrCreateItem(conn *sqlite.Conn, itemName string, c *gin.Context, minecraftId *string) (*int32, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"item.get_or_create.db")
	defer span.End()
    normalizedName := misc.NormalizeString(itemName)
    var id int32
	var isDBIdNull bool
    var found bool

    selectQuery := `
		SELECT id, name, normalized_name, minecraft_id
		FROM item 
		WHERE normalized_name = ?;`
    err := sqlitex.Execute(conn, selectQuery, &sqlitex.ExecOptions{
        Args: []any{normalizedName},
        ResultFunc: func(stmt *sqlite.Stmt) error {
        	id = stmt.ColumnInt32(0)
			isDBIdNull = stmt.ColumnIsNull(3)
            found = true
            return nil
        },
    })

	if err != nil {
        return nil, err
    }

	if found {
		if minecraftId != nil && isDBIdNull {
			err = sqlitex.Execute(conn,
				`UPDATE item SET minecraft_id = ? WHERE id = ? AND minecraft_id IS NULL`,
				&sqlitex.ExecOptions{
					Args: []any{*minecraftId, id},
				},
			)
		}
		return &id, err
	}
	var minecraftArg any

	if minecraftId != nil {
		minecraftArg = *minecraftId
	} else {
		minecraftArg = nil
	}

    insertQuery := `
		INSERT INTO item (name, normalized_name,minecraft_id) 
		VALUES (?, ?, ?) 
		RETURNING id, name, minecraft_id;`
	formatedName := misc.FormatString(itemName)
    err = sqlitex.Execute(conn, insertQuery, &sqlitex.ExecOptions{
        Args: []any{formatedName, normalizedName,minecraftArg},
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

func GetItemInfo(conn *sqlite.Conn, c *gin.Context, itemId int) (*dto.ItemStats,error){
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.item.info.db")
	defer span.End()
	query := `SELECT 
			item.id, item.name, DATE(b_i.record_date) as day,
			MIN(b_i.price), AVG(b_i.price), MAX(b_i.price), COUNT(DISTINCT b_i.id),
			(
				SELECT COALESCE(SUM(i_b.quantity),0) 
				FROM item_in_barrel AS i_b
				JOIN storage_snapshot as snap ON snap.id = i_b.snapshot_id
				WHERE i_b.item_id = item.id 
					AND DATE(snap.record_date) = DATE(b_i.record_date)
			) AS total_quantity,item.minecraft_id
		FROM item 
		LEFT JOIN barrel_item as b_i ON b_i.item_id = item.id
		WHERE item.id = ? 
		GROUP BY b_i.item_id, DATE(b_i.record_date)
	`
	var item dto.ItemStats
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item.Id = stmt.ColumnInt(0)
			item.Name = stmt.ColumnText(1)
			item.MinecraftId = stmt.ColumnText(8)
			price := dto.ItemPrice{Day: stmt.ColumnText(2),Min: stmt.ColumnFloat(3),Average: stmt.ColumnFloat(4),Max: stmt.ColumnFloat(5)}
			signsCount := dto.SignsInfo{Day: stmt.ColumnText(2), Count: stmt.ColumnInt(6)}
			quantityInfo := dto.StoredInfo{Day: stmt.ColumnText(2), Quantity: stmt.ColumnInt(7)}
			item.SignsInfo = append(item.SignsInfo, signsCount)
			item.StoredInfo = append(item.StoredInfo, quantityInfo)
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