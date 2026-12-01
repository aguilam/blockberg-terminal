package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func CreateBarrelItems(conn *sqlite.Conn, barrels []dto.AddBarrelStruct, c *gin.Context) error {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "barrels.post_batch.db")
	defer span.End()
	if len(barrels) == 0 {
		return nil
	}
	var query strings.Builder
	query.WriteString(`
		INSERT INTO barrel_item (
			item_id, barrel_id, seller_id,
			quantity, price, benefit_ratio, barrel_text
		)
		VALUES
	`)
	args := make([]any, 0, len(barrels)*7)

	for i, barrel := range barrels {
		if i > 0 {
			query.WriteByte(',')
		}

		query.WriteString("(?, ?, ?, ?, ?, ?, ?)")

		args = append(args,
			*barrel.ItemId,
			*barrel.BarrelId,
			*barrel.SellerId,
			barrel.Quantity,
			barrel.Price,
			barrel.BenefitRatio,
			barrel.BarrelText,
		)
	}
	err := sqlitex.Execute(conn, query.String(), &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			//			id = stmt.ColumnInt32(0)
			return nil
		},
		Args: args,
	})
	if err != nil {
		return err
	}
	return nil
}

func CreateBarrelItem(conn *sqlite.Conn, itemId int32, barrelId int, sellerId int32, recognizedBarrel dto.RecognizedBarrelItem, barrelText string, c *gin.Context) (*int32, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "barrels.post.db")
	defer span.End()
	var id int32
	stmt := `
		INSERT INTO barrel_item (item_id, barrel_id, seller_id, quantity, price, benefit_ratio, barrel_text)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id
	`
	err := sqlitex.Execute(conn, stmt, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id = stmt.ColumnInt32(0)
			return nil
		},
		Args: []any{itemId, barrelId, sellerId, recognizedBarrel.Quantity, recognizedBarrel.Price, recognizedBarrel.BenefitRatio, barrelText},
	})
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func GetItemMaxPrices(conn *sqlite.Conn,c *gin.Context) ([]misc.DatedData[dto.BarrelItem],error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.items.prices.db")
	defer span.End()
	query := `WITH daily AS (
	    SELECT 
	        b_i.id, b_i.quantity, 
			b_i.price, b_i.benefit_ratio, b_i.record_date,
			item.id, item.name,
	        date(b_i.record_date) as day
	    FROM barrel_item as b_i
	    JOIN item ON b_i.item_id = item.id
		GROUP BY item.id
	),
	ranked AS (
	    SELECT *,
	        ROW_NUMBER() OVER (
	            PARTITION BY day 
	            ORDER BY price DESC, id
	        ) as position
	    FROM daily
	    WHERE benefit_ratio > 0
	)
	SELECT *
	FROM ranked
	WHERE position <= 5 
	ORDER BY day, position`
	var result []misc.DatedData[dto.BarrelItem]
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.BarrelItem{
				Id: stmt.ColumnInt32(0),
				Item: dto.Item{
					Id: stmt.ColumnInt32(5),
					Name: stmt.ColumnText(6),
				},
				Quantity: stmt.ColumnInt32(1),
				Price: stmt.ColumnInt32(2),
				BenefitRatio: float32(stmt.ColumnFloat(3)),
				RecordDate: stmt.ColumnText(4),
			}
			day := stmt.ColumnText(7)
			if len(result) == 0 || result[len(result)-1].Day != day {
				result = append(result, misc.DatedData[dto.BarrelItem]{
					Day:   day,
					Data: []dto.BarrelItem{},
				})
			}
			result[len(result)-1].Data = append(
				result[len(result)-1].Data,
				item,
			)
			return nil
		},
	})
	if err != nil {
		return nil,err
	}
	return result,nil
}

func GetBarrelsMaxPrices(conn *sqlite.Conn,c *gin.Context) ([]misc.DatedData[dto.BarrelItem],error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.barrels.prices.db")
	defer span.End()
	query := `WITH daily AS (
	    SELECT 
	        b_i.id, b_i.quantity, 
			b_i.price, b_i.benefit_ratio, b_i.record_date,
			item.id, item.name,
	        date(b_i.record_date) as day
	    FROM barrel_item as b_i
	    JOIN item ON b_i.item_id = item.id
	),
	ranked AS (
	    SELECT *,
	        ROW_NUMBER() OVER (
	            PARTITION BY day 
	            ORDER BY price DESC, id
	        ) as position
	    FROM daily
	    WHERE benefit_ratio > 0
	)
	SELECT *
	FROM ranked
	WHERE position <= 5 
	ORDER BY day, position`
	var result []misc.DatedData[dto.BarrelItem]
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.BarrelItem{
				Id: stmt.ColumnInt32(0),
				Item: dto.Item{
					Id: stmt.ColumnInt32(5),
					Name: stmt.ColumnText(6),
				},
				Quantity: stmt.ColumnInt32(1),
				Price: stmt.ColumnInt32(2),
				BenefitRatio: float32(stmt.ColumnFloat(3)),
				RecordDate: stmt.ColumnText(4),
			}
			day := stmt.ColumnText(7)
			if len(result) == 0 || result[len(result)-1].Day != day {
				result = append(result, misc.DatedData[dto.BarrelItem]{
					Day:   day,
					Data: []dto.BarrelItem{},
				})
			}
			result[len(result)-1].Data = append(
				result[len(result)-1].Data,
				item,
			)
			return nil
		},
	})
	if err != nil {
		return nil,err
	}
	return result,nil
}

func GetBarrelItemsByQuery(conn *sqlite.Conn, query string, page int, pageSize int,c *gin.Context) (*dto.BarrelItemResponse, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"barrels.search.db")
	defer span.End()
	normalized_query := misc.NormalizeString(query)
	var barrels []dto.BarrelItemFull;
	offset := (page - 1) * pageSize
	var total int;

	sqlite_query := `
		SELECT id, name, username, price, quantity, x, y, z, benefit_ratio, record_date, snapshots_count FROM (
		    SELECT 
		        barrel.id, 
		        item.name, 
		        seller.username, 
		        barrel_item.price, 
		        barrel_item.quantity, 
		        barrel.x, 
		        barrel.y, 
		        barrel.z, 
		        barrel_item.benefit_ratio, 
		        barrel_item.record_date, 
		        item.normalized_name, 
		        ROW_NUMBER() OVER (
		            PARTITION BY barrel_item.barrel_id
		            ORDER BY barrel_item.record_date DESC, barrel_item.id DESC
		        ) AS barrel_pos,
		        COUNT(snapshot.id) OVER (PARTITION BY barrel_item.barrel_id) AS snapshots_count
		    FROM item
		    JOIN barrel_item ON barrel_item.item_id = item.id
		    JOIN barrel ON barrel.id = barrel_item.barrel_id
		    LEFT JOIN storage_snapshot AS snapshot ON snapshot.barrel_id = barrel.id
		    JOIN seller ON seller.id = barrel_item.seller_id
		)
		WHERE barrel_pos = 1 AND normalized_name LIKE '%' || ? || '%'
		ORDER BY benefit_ratio DESC, INSTR(normalized_name, ?) ASC, LENGTH(normalized_name) ASC
		LIMIT ?
		OFFSET ?
	`
	err := sqlitex.Execute(conn,sqlite_query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			record_date, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(9))
			barrel := dto.BarrelItemFull{
				Id: stmt.ColumnInt(0),
				Name: stmt.ColumnText(1),
				Seller: stmt.ColumnText(2),
				Price: stmt.ColumnInt(3),
				Quantity: stmt.ColumnInt(4),
				X: stmt.ColumnInt(5),
				Y: stmt.ColumnInt(6),
				Z: stmt.ColumnInt(7),
				BenefitRatio: float32(stmt.ColumnFloat(8)),
				SnapshotsCount: stmt.ColumnInt(10),
				RecordDate: record_date,
			}
			barrels = append(barrels, barrel)
			return nil
		},
		Args: []any{normalized_query,normalized_query,pageSize,offset},
	})

	if err != nil {
		return nil,err
	}

	sqlite_query = `
		SELECT COUNT(*) FROM (
			SELECT barrel_item.id,
				ROW_NUMBER() OVER (
    				PARTITION BY barrel_item.barrel_id
    				ORDER BY barrel_item.record_date DESC, barrel_item.id DESC
				) AS barrel_pos, item.normalized_name
			FROM item
			JOIN barrel_item ON barrel_item.item_id = item.id
		)
		WHERE barrel_pos = 1 AND normalized_name LIKE '%' || ? || '%'
	`
	err = sqlitex.Execute(conn,sqlite_query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			total = int(stmt.ColumnInt32(0))
			return nil
		},
		Args: []any{normalized_query},
	})

	if err != nil {
		return nil,err
	}
	return &dto.BarrelItemResponse{Barrels: barrels, Total: total, Page: page, Limit: pageSize}, nil
}


func GetBarrelsMaxBenefit(conn *sqlite.Conn, c *gin.Context) ([]misc.DatedData[dto.BarrelItem],error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.barrels.benefits.db")
	defer span.End()
	query := `WITH daily AS (
	    SELECT 
	        b_i.id, b_i.quantity, 
			b_i.price, b_i.benefit_ratio, b_i.record_date,
			item.id, item.name,
	        date(b_i.record_date) as day
	    FROM barrel_item as b_i
	    JOIN item ON b_i.item_id = item.id
	),
	ranked AS (
	    SELECT *,
	        ROW_NUMBER() OVER (
	            PARTITION BY day 
	            ORDER BY benefit_ratio DESC, id
	        ) as position
	    FROM daily
	    WHERE benefit_ratio > 0
	)
	SELECT *
	FROM ranked
	WHERE position <= 5 
	ORDER BY day, position`
	var result []misc.DatedData[dto.BarrelItem]
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.BarrelItem{
				Id: stmt.ColumnInt32(0),
				Item: dto.Item{
					Id: stmt.ColumnInt32(5),
					Name: stmt.ColumnText(6),
				},
				Quantity: stmt.ColumnInt32(1),
				Price: stmt.ColumnInt32(2),
				BenefitRatio: float32(stmt.ColumnFloat(3)),
				RecordDate: stmt.ColumnText(4),
			}
			day := stmt.ColumnText(7)
			if len(result) == 0 || result[len(result)-1].Day != day {
				result = append(result, misc.DatedData[dto.BarrelItem]{
					Day:   day,
					Data: []dto.BarrelItem{},
				})
			}
			result[len(result)-1].Data = append(
				result[len(result)-1].Data,
				item,
			)
		return nil
	},
	})
	if err != nil {
	return nil,err
	}
	return result,nil
}