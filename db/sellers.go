package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"
	"encoding/json"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func SearchSellerByName(conn *sqlite.Conn, c *gin.Context, sellerName string,page int, pageSize int) (*dto.SellerSearchResponse, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "seller.search.db")
	defer span.End()
	offset := (page - 1) * pageSize
	query := `SELECT id, username, minecraft_uuid 
		FROM seller 
		WHERE normalized_username
		LIKE '%' || ? || '%'  
		LIMIT ?
		OFFSET ?`
	var sellers []dto.Seller
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			sellers = append(sellers, dto.Seller{Id: stmt.ColumnInt32(0), Name: stmt.ColumnText(1), UUID: stmt.ColumnText(2)})
			return nil
		},
		Args: []any{sellerName,pageSize,offset},
	})
	if err != nil {
		return nil, err
	}
	query = `SELECT COUNT(*)
		FROM seller 
		WHERE normalized_username
		LIKE '%' || ? || '%'  `
	var total int
	err = sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			total = stmt.ColumnInt(0)
			return nil
		},
		Args: []any{sellerName},
	})
	if err != nil {
		return nil, err
	}
	return &dto.SellerSearchResponse{Sellers: sellers,Total: total,Limit: pageSize,Page: page}, nil
}

func CreateSeller(conn *sqlite.Conn, name string, minecraft_id *string, c *gin.Context) (*int32, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"seller.post.db")
	defer span.End()
	normalized_username := misc.NormalizeStringWithNumbers(name)
	name = misc.FormatStringWithNumbers(name)
	var id int32
	var uuid any = nil
	if minecraft_id != nil {
	    uuid = *minecraft_id
	}

	stmt := `
		INSERT INTO seller (username,normalized_username,minecraft_uuid)
		VALUES (?, ?, ?)
		RETURNING id
	`
	err := sqlitex.Execute(conn,stmt,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id = stmt.ColumnInt32(0)
			return nil
		},
		Args: []any{name,normalized_username,uuid},
	})
	if err != nil{
		return nil,err
	}
	return &id,nil
}

func GetSellerById(conn *sqlite.Conn,sellerId int, c *gin.Context) (*dto.SellerInfo, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"seller.search.id.db")
	defer span.End()
	var found bool
	var seller dto.SellerInfo
	stmt := `
		WITH barrels AS (
			SELECT * 
			FROM (
				SELECT
					ROW_NUMBER() OVER (
            			PARTITION BY b_i.barrel_id
            			ORDER BY b_i.record_date DESC, b_i.id DESC
        			) AS barrel_pos,
					b_i.id as sign_id,
					b_i.price,
					b_i.quantity,
					b_i.benefit_ratio, 
					b_i.seller_id,
					item.id as item_id, 
					item.name, 
					item.minecraft_id,
					b.id as barrel_id, b.x, b.y, b.z
				FROM barrel_item as b_i
				JOIN item ON b_i.item_id = item.id
				JOIN barrel as b ON b.id = b_i.barrel_id 
			)
			WHERE seller_id = ? AND barrel_pos = 1
		)
		SELECT 
			id, username, minecraft_uuid, 
			COUNT(b.sign_id), 
    		COALESCE(
    		    json_group_array(
    		        json_object(
    		            'id', b.sign_id,
    		            'item', json_object(
    		                'id', b.item_id,
    		                'name', b.name,
    		                'minecraftId', b.minecraft_id
    		            ),
    		            'barrel', json_object(
    		                'id', b.barrel_id,
    		                'x', b.x,
    		                'y', b.y,
    		                'z', b.z
    		            ),
    		            'quantity', b.quantity,
    		            'price', b.price,
    		            'benefitRatio', b.benefit_ratio
    		        )
    		    ),
    		    '[]'
    		) AS barrels
		FROM seller
		LEFT JOIN barrels as b ON 1 = 1
		WHERE seller.id = ?`
	err := sqlitex.Execute(conn,stmt,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			signsRaw := stmt.ColumnText(4)
			var barrels []dto.BarrelItemWithoutSeller
			if signsRaw != "" {
				if err := json.Unmarshal([]byte(signsRaw), &barrels); err != nil {
					return err
				}
			}
			seller = dto.SellerInfo{Id: stmt.ColumnInt32(0),Name: stmt.ColumnText(1),UUID: stmt.ColumnText(2),CurrentBarrelsCount: stmt.ColumnInt(3),Barrels: barrels}
			found = true
			return nil
		},
		Args: []any {sellerId,sellerId},
	})
	if err != nil {
		return nil, err
	}
	if !found {
		return nil,nil
	}
	return &seller, nil
}

func GetSellerByName(conn *sqlite.Conn,sellerName string, c *gin.Context) (*int32, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"seller.search.name.db")
	defer span.End()
	normalizedName := misc.NormalizeStringWithNumbers(sellerName)
	found := false
	var id int32
	stmt := `
		SELECT id FROM seller
		WHERE normalized_username = ?`
	err := sqlitex.Execute(conn,stmt,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id = stmt.ColumnInt32(0)
			found = true
			return nil
		},
		Args: []any {normalizedName},
	})
	if err != nil {
		return nil, err
	}
	if !found {
		return nil,nil
	}
	return &id, nil
}

func GetSellersStats(conn *sqlite.Conn,c *gin.Context) (*dto.SellersStats, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"seller.stats.db")
	defer span.End()
	stmt := `
		SELECT COUNT(id), 
			(
				SELECT COUNT(DISTINCT seller.id)
				FROM seller
				JOIN barrel_item AS b_i ON b_i.seller_id = seller.id
				WHERE datetime(b_i.record_date) >= datetime('now', '-7 days')
			)
		FROM seller`
	var stats dto.SellersStats
	err := sqlitex.Execute(conn,stmt,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			stats = dto.SellersStats{SellersCount: stmt.ColumnInt(0),ActiveSellersCount: stmt.ColumnInt(1)}
			return nil
		},
	})
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func GetTopSellers(conn *sqlite.Conn,c *gin.Context) ([]misc.DatedData[dto.SellerShort],error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.sellers.top.db")
	defer span.End()
	query := `WITH daily AS (
		SELECT 
			seller.id,
			seller.username,
			seller.minecraft_uuid, 
			COUNT(*) AS barrels_count,
			date(b_i.record_date) AS day
		FROM barrel_item as b_i
		JOIN seller ON seller.id = b_i.seller_id
		GROUP BY date(b_i.record_date), seller_id
		),
		ranked AS (
		    SELECT *,
		        ROW_NUMBER() OVER (
		            PARTITION BY day
		            ORDER BY barrels_count DESC, id
		        ) AS position
		    FROM daily
		)
		SELECT *
		FROM ranked
		WHERE position <= 5
		ORDER BY day, position
		`
	var result []misc.DatedData[dto.SellerShort]
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id := stmt.ColumnInt(0)
			username := stmt.ColumnText(1)
			uuid := stmt.ColumnText(2)
			barrelsCount := stmt.ColumnInt(3)
			day := stmt.ColumnText(4)
			seller := dto.SellerShort{Id: id,Name: username,UUID: uuid,BarrelsCount: barrelsCount}
			if len(result) == 0 || result[len(result)-1].Day != day {
				result = append(result, misc.DatedData[dto.SellerShort]{
					Day:   day,
					Data: []dto.SellerShort{},
				})
			}
			result[len(result)-1].Data = append(
				result[len(result)-1].Data,
				seller,
			)
			return nil
		},
	})
	if err != nil {
		return nil,err
	}
	return result,nil
}

func GetOrCreateSeller(conn *sqlite.Conn, sellerName string, c *gin.Context) (*int32, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "seller.get_or_create.db")
	defer span.End()
	sellerId, err := GetSellerByName(conn, sellerName, c)
	if sellerId == nil || err != nil {
		id, err := misc.GetUserMinecraftUUID(sellerName)
		sellerId, err = CreateSeller(conn, sellerName, &id, c)
		if err != nil {
			return nil, err
		}
	}
	return sellerId, nil
}