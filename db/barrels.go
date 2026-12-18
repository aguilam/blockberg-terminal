package db

import (
	"blockberg-terminal/dto"
	"blockberg-terminal/telemetry"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func CreateBarrel(conn *sqlite.Conn, x int, y int, z int, c *gin.Context) (*int, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "barrel.post.db")
	defer span.End()
	var id int
	stmt := `
		INSERT INTO barrel (x,y,z)
		VALUES (?, ?, ?)
		RETURNING id
	`
	err := sqlitex.Execute(conn, stmt, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id = stmt.ColumnInt(0)
			return nil
		},
		Args: []any{x, y, z},
	})
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func GetBarrelsBySellerId(conn *sqlite.Conn,sellerId int32, c *gin.Context) ([]dto.BarrelItem, error){
	_,span := telemetry.DTracer.Start(c.Request.Context(),"sellers.barrels.db")
	defer span.End()
	query := `
		SELECT 
			b_item.id, b_item.item_id, b_item.barrel_id, b_item.seller_id, b_item.quantity, 
    		b_item.price, b_item.benefit_ratio, b_item.record_date,
			item.id, item.name
		FROM barrel_item as b_item
		JOIN seller ON b_item.seller_id = seller.id
		JOIN item ON b_item.item_id = item.id
		WHERE seller.id = ?;`
	var sellerBarrels []dto.BarrelItem
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.BarrelItem{
				Id: stmt.ColumnInt32(0),
				Item: dto.Item{
					Id: stmt.ColumnInt32(8),
					Name: stmt.ColumnText(9),
				},
				Quantity: stmt.ColumnInt32(4),
				Price: stmt.ColumnInt32(5),
				BenefitRatio: float32(stmt.ColumnFloat(6)),
				RecordDate: stmt.ColumnText(7),
			}
			sellerBarrels = append(sellerBarrels, item)
			return nil
		},
		Args: []any{sellerId},
	})
	if err != nil {
		return nil,fmt.Errorf("Get barrel by seller error: %w",err)
	}
	return sellerBarrels,nil
}

func GetBarrelByCords(conn *sqlite.Conn, x int, y int, z int,c *gin.Context) (*int,error){
	_,span := telemetry.DTracer.Start(c.Request.Context(),"barrel.get.coords.db")
	defer span.End()
	query := `
		SELECT id FROM barrel
		WHERE x = ? AND y = ? AND z = ?`
	var id int
	var found bool
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id = stmt.ColumnInt(0)
			found = true
			return nil
		},
		Args: []any{x,y,z},
	})
	if err != nil {
        return nil, err
    }
	if !found {
		return nil,nil
	}
	return &id,nil
}

func GetOrCreateBarrel(conn *sqlite.Conn, x int, y int, z int, c *gin.Context) (*int,error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"barrel.get_or_create.db")
	defer span.End()
	barrelId, err := GetBarrelByCords(conn,x,y,z,c)
	if barrelId == nil {
	  barrelId, err = CreateBarrel(conn,x,y,z,c)
	  if err != nil {
		return nil,err
	  }
	}
	return barrelId,nil
}

func GetBarrelInfo(conn *sqlite.Conn, barrelId int,c *gin.Context) (*dto.BarrelInfo,error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"barrels.info.db")
	defer span.End()
	var barrelInfo dto.BarrelInfo
	var lastSnapshotId int
	var found bool
	
	query := `
		SELECT barrel.id, barrel.x, barrel.y, barrel.z, bi.barrel_text, 
			item.id, item.name, item.minecraft_id, 
			seller.id, seller.username,seller.minecraft_uuid, 
			bi.price, bi.quantity, bi.benefit_ratio, bi.record_date, 
			snapshot.id, snapshot.record_date
		FROM barrel
		JOIN barrel_item bi ON bi.id = (SELECT id FROM barrel_item WHERE barrel_id = ? ORDER BY record_date DESC, id DESC LIMIT 1)
		JOIN item ON item.id = bi.item_id
		JOIN seller ON seller.id = bi.seller_id
		LEFT JOIN storage_snapshot as snapshot ON snapshot.id = (SELECT id FROM storage_snapshot WHERE barrel_id = ? ORDER BY record_date DESC, id DESC LIMIT 1) 
		WHERE barrel.id = ?
	`
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			record_date, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(14))
			barrelInfo.Id = stmt.ColumnInt(0)
			barrelInfo.X = stmt.ColumnInt(1)
			barrelInfo.Y = stmt.ColumnInt(2)
			barrelInfo.Z = stmt.ColumnInt(3)
			barrelInfo.BarrelText = stmt.ColumnText(4)
			barrelInfo.Item = dto.Item{Id: stmt.ColumnInt32(5),Name: stmt.ColumnText(6),MinecraftId: stmt.ColumnText(7)}
			barrelInfo.Seller = dto.Seller{Id: stmt.ColumnInt32(8),Name: stmt.ColumnText(9),UUID: stmt.ColumnText(10)}
			barrelInfo.Price = stmt.ColumnInt(11)
			barrelInfo.Quantity = stmt.ColumnInt(12)
			barrelInfo.BenefitRatio = float32(stmt.ColumnFloat(13))

			barrelInfo.RecordDate = record_date
			lastSnapshotId = stmt.ColumnInt(15)
			snapshot_date, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(16))
			barrelInfo.ItemsSnapshot.RecordDate = snapshot_date
			found = true
			return nil
		},
		Args: []any{barrelId,barrelId,barrelId},
	})
	if err != nil {
		return nil, err
	}

	query = `
		SELECT item.name, quantity
		FROM item_in_barrel
		JOIN item ON item.id = item_in_barrel.item_id
		WHERE snapshot_id = ?
	`

	err = sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			item := dto.ItemInBarrel{
				Name: stmt.ColumnText(0),
				Quantity: stmt.ColumnInt32(1),
			}
			barrelInfo.ItemsSnapshot.Items = append(barrelInfo.ItemsSnapshot.Items, item)
			return nil
		},
		Args: []any{lastSnapshotId},
	})
	if err != nil {
		return nil, err
	}

	if !found {
		return nil,nil
	}

	return &barrelInfo, nil
}

func GetBarrelsWithCords(conn *sqlite.Conn,c *gin.Context) ([]dto.BarrelWithState,error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.barrels.all.db")
	defer span.End()
	query := `SELECT 
		id, x, y, z, 
		CASE
       		WHEN EXISTS (
       		    SELECT 1 FROM storage_snapshot AS snap
       		    WHERE snap.barrel_id = barrel.id AND snap.record_date < datetime('now', '-7 days')
       		) THEN 1
       		WHEN EXISTS (
       		    SELECT 1 FROM barrel_item b_i
       		    WHERE b_i.barrel_id = barrel.id AND b_i.record_date < datetime('now','-7 days')
       		) THEN 0
       		ELSE -1
    	END AS state
		FROM barrel
		`
	barrels := []dto.BarrelWithState{}
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			id := stmt.ColumnInt(0)
			x := stmt.ColumnInt(1)
			y := stmt.ColumnInt(2)
			z := stmt.ColumnInt(3)
			state := stmt.ColumnInt(4)
			barrel := dto.BarrelWithState{Id: id,X: x,Y: y,Z: z,State: state}
			barrels = append(barrels,barrel)
			return nil
		},
	})
	if err != nil {
		return nil,err
	}
	return barrels,nil
}

func GetAllBarrelSigns(conn *sqlite.Conn, c *gin.Context, barrelId int) ([]dto.BarrelItemWithoutBarrel,error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.barrels.signs.db")
	defer span.End()
	query := `SELECT 		        
			b_i.id,
			b_i.price, 
			b_i.quantity, 
			b_i.benefit_ratio, 
			b_i.record_date, 
			item.id,
			item.name,
			item.minecraft_id,
			seller.id,
			seller.username,
			seller.minecraft_uuid
		FROM barrel_item as b_i  
		JOIN seller ON seller.id = b_i.seller_id 
		JOIN item ON item.id = b_i.item_id
		WHERE b_i.barrel_id = ?
		ORDER BY b_i.record_date DESC`
	var signs []dto.BarrelItemWithoutBarrel
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			record_date, _ := time.Parse("2006-01-02 15:04:05",stmt.ColumnText(4))
			sign := dto.BarrelItemWithoutBarrel{
				Id: stmt.ColumnInt(0),
				Item: dto.Item{Id: stmt.ColumnInt32(5),Name: stmt.ColumnText(6),MinecraftId: stmt.ColumnText(7)},
				Seller: dto.Seller{Id: stmt.ColumnInt32(8),Name: stmt.ColumnText(9),UUID: stmt.ColumnText(10)},
				Price: stmt.ColumnInt(1),
				Quantity: stmt.ColumnInt(2),
				BenefitRatio: float32(stmt.ColumnFloat(3)),
				RecordDate: record_date,
			}
			signs = append(signs,sign)
			return nil
		},
		Args: []any{barrelId},
	})
	if err != nil {
		return nil,err
	}
	return signs,nil
}

func GetAllBarrelSnapshots(conn *sqlite.Conn, c *gin.Context, barrelId int) ([]dto.ItemsSnapshot,error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"stats.barrels.signs.db")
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
		JOIN barrel ON snap.barrel_id = barrel.id
		WHERE snap.barrel_id = ?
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
		Args: []any{barrelId},
	})
	if err != nil {
		return nil,err
	}
	return snapshots,nil
}