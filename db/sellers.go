package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/misc"
	"blockberg-terminal/telemetry"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func SearchSellerByName(conn *sqlite.Conn, c *gin.Context, sellerName string) ([]dto.Seller, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "seller.search.db")
	defer span.End()
	query := `SELECT id, username, minecraft_uuid FROM seller WHERE normalized_username LIKE '%' || ? || '%'`
	var sellers []dto.Seller
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			sellers = append(sellers, dto.Seller{Id: stmt.ColumnInt32(0), Name: stmt.ColumnText(1), UUID: stmt.ColumnText(2)})
			return nil
		},
		Args: []any{sellerName},
	})
	if err != nil {
		return nil, err
	}
	return sellers, nil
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

func GetSellerById(conn *sqlite.Conn,sellerId int, c *gin.Context) (*dto.Seller, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"seller.search.id.db")
	defer span.End()
	var found bool
	var seller dto.Seller
	stmt := `
		SELECT id, username, minecraft_uuid FROM seller
		WHERE id = ?`
	err := sqlitex.Execute(conn,stmt,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			seller = dto.Seller{Id: stmt.ColumnInt32(0),Name: stmt.ColumnText(1),UUID: stmt.ColumnText(2)}
			found = true
			return nil
		},
		Args: []any {sellerId},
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