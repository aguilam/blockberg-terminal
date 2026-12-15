package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"encoding/json"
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
		SELECT b_i_id, price, quantity, benefit_ratio, record_date, item_id, name, minecraft_id, seller_id, username, minecraft_uuid, barrel_id, x, y, z, snapshots_count FROM (
		    SELECT 
		        barrel_item.id AS b_i_id,
				barrel_item.price, 
		        barrel_item.quantity, 
				barrel_item.benefit_ratio, 
		        barrel_item.record_date, 
				item.id AS item_id,
		        item.name,
				item.normalized_name,
				item.minecraft_id,
				seller.id AS seller_id,
		        seller.username,
				seller.minecraft_uuid,
				barrel.id AS barrel_id,
		        barrel.x, 
		        barrel.y, 
		        barrel.z,
				COUNT(snapshot.id) OVER (PARTITION BY barrel_item.barrel_id) AS snapshots_count,
		        ROW_NUMBER() OVER (
		            PARTITION BY barrel_item.barrel_id
		            ORDER BY barrel_item.record_date DESC, barrel_item.id DESC
		        ) AS barrel_pos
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
			record_date, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(4))
			barrel := dto.BarrelItemFull{
				Id: stmt.ColumnInt(0),
				Item: dto.Item{Id: stmt.ColumnInt32(5),Name: stmt.ColumnText(6),MinecraftId: stmt.ColumnText(7)},
				Seller: dto.Seller{Id: stmt.ColumnInt32(8),Name: stmt.ColumnText(9),UUID: stmt.ColumnText(10)},
				Price: stmt.ColumnInt(1),
				Quantity: stmt.ColumnInt(2),
				Barrel: dto.BarrelWithCords{Id: stmt.ColumnInt(11),X: stmt.ColumnInt(12),Y: stmt.ColumnInt(13),Z: stmt.ColumnInt(14)},
				BenefitRatio: float32(stmt.ColumnFloat(3)),
				SnapshotsCount: stmt.ColumnInt(15),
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

func GetSign(conn *sqlite.Conn, c *gin.Context, signId int) (*dto.BarrelItemFullInfo,error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(),"signs.get.db")
	defer span.End()
	query := `SELECT 
			b_i.id,b_i.price,b_i.quantity,b_i.benefit_ratio,b_i.barrel_text,b_i.record_date,
			item.id,item.name,item.minecraft_id,
			seller.id,seller.username,seller.minecraft_uuid,
			barrel.id,barrel.x,barrel.y,barrel.z,
			(
				SELECT 
					json_object(
						'barrel', json_object('id',barrel.id,'x',barrel.x,'y',barrel.y,'z',barrel.z),
						'recordDate',strftime('%Y-%m-%dT%H:%M:%fZ', snap.record_date),
						'items', (
								SELECT 
								json_group_array(
									json_object('name', sub_i.name, 'quantity', sub_ib.quantity,'minecraftId',sub_i.minecraft_id)
								)
								FROM item_in_barrel AS sub_ib
								JOIN item AS sub_i ON sub_i.id = sub_ib.item_id
								WHERE sub_ib.snapshot_id = snap.id
							)
					) AS snapshot
				FROM storage_snapshot AS snap 
				WHERE snap.barrel_id = barrel.id 
				ORDER BY snap.record_date DESC
				LIMIT 1
			) AS snapshot
		FROM barrel_item AS b_i
		JOIN item ON b_i.item_id = item.id
		JOIN seller ON b_i.seller_id = seller.id
		JOIN barrel ON b_i.barrel_id = barrel.id
		WHERE b_i.id = ?`
	var sign dto.BarrelItemFullInfo
	found := false
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			recordDate, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(5))
			raw := stmt.ColumnText(16)
			var snapshot *dto.ItemsSnapshot
			if raw != ""  {
				if err := json.Unmarshal([]byte(raw),&snapshot); err != nil {
					return err
				}
			} else {
				snapshot = nil
			}
			sign = dto.BarrelItemFullInfo{
				Id: stmt.ColumnInt(0),
				Price: stmt.ColumnInt(1),
				Quantity: stmt.ColumnInt(2),
				BenefitRatio: float32(stmt.ColumnFloat(3)),
				Message: stmt.ColumnText(4),
				RecordDate: recordDate,
				Item: dto.Item{Id: stmt.ColumnInt32(6),Name: stmt.ColumnText(7),MinecraftId: stmt.ColumnText(8)},
				Seller: dto.Seller{Id: stmt.ColumnInt32(9),Name: stmt.ColumnText(10),UUID: stmt.ColumnText(11)},
				Barrel: dto.BarrelWithCords{Id: stmt.ColumnInt(12),X: stmt.ColumnInt(13),Y: stmt.ColumnInt(14),Z: stmt.ColumnInt(15)},
				Snapshot: snapshot,
			}
			found = true
			return nil
		},
		Args: []any{signId},
	})
	if err != nil {
		return nil,err
	}
	if !found {
		return nil,nil
	}
	return &sign,nil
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

func SignExistsToday(conn *sqlite.Conn,c * gin.Context,barrelId int) (bool,error) {
	query := `SELECT EXISTS(
		SELECT 1 
		FROM barrel_item as b_i
		WHERE date(b_i.record_date) = date('now') AND b_i.barrel_id = ?
		)`
	var isExists bool
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
            isExists = stmt.ColumnBool(0)
            return nil
		},
		Args: []any{barrelId},
	})
	if err != nil {
		return false,err
	}
	return isExists,nil
}