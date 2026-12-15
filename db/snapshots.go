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

func GetItemsSnapshotByQuery(conn *sqlite.Conn, query string, page int, pageSize int, c *gin.Context) (*dto.PaginatedSnapshotSearchResponse, error) {
	_, span := telemetry.DTracer.Start(c.Request.Context(), "snapshots.search.db")
	defer span.End()
	normalized_query := misc.NormalizeString(query)
	var snapshots []dto.ItemsSnapshot
	offset := (page - 1) * pageSize
	var total int
	sqlite_query := `
		SELECT id,barrel_id,x,y,z, record_date,items FROM (
			SELECT 
				snapshot.id,
				barrel.id AS barrel_id,
				barrel.x, 
				barrel.y, 
				barrel.z, 
				snapshot.record_date, 
				ROW_NUMBER() OVER (
					PARTITION by snapshot.barrel_id 
					ORDER BY snapshot.record_date DESC, snapshot.id DESC
				) AS snapshot_pos,
				(
                	SELECT json_group_array(
                	    json_object('name', sub_i.name, 'quantity', sub_ib.quantity,'minecraftId',sub_i.minecraft_id)
                	)
                	FROM item_in_barrel AS sub_ib
                	JOIN item AS sub_i ON sub_i.id = sub_ib.item_id
                	WHERE sub_ib.snapshot_id = snapshot.id
            	) AS items
			FROM item
			JOIN item_in_barrel AS ib ON ib.item_id = item.id
			JOIN storage_snapshot AS snapshot ON snapshot.id = ib.snapshot_id
			JOIN barrel ON barrel.id = snapshot.barrel_id
			WHERE item.normalized_name LIKE '%' || ? || '%'
			GROUP BY snapshot.id
		)
		WHERE snapshot_pos = 1 
		LIMIT ?
		OFFSET ?
	`
	err := sqlitex.Execute(conn, sqlite_query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			record_date, err := time.Parse("2006-01-02 15:04:05", stmt.ColumnText(5))
			if err != nil {
				return err
			}
			itemsRaw := stmt.ColumnText(6)
			var items []dto.ItemInBarrel
			if itemsRaw != "" {
				if err := json.Unmarshal([]byte(itemsRaw), &items); err != nil {
					return err
				}
			}
			snapshot := dto.ItemsSnapshot{
				Id:         stmt.ColumnInt(0),
				Barrel: dto.BarrelWithCords{
					Id: 		stmt.ColumnInt(1),
					X:          stmt.ColumnInt(2),
					Y:          stmt.ColumnInt(3),
					Z:          stmt.ColumnInt(4),
				},
				Items:      items,
				RecordDate: record_date,
			}
			snapshots = append(snapshots, snapshot)
			return nil
		},
		Args: []any{normalized_query, pageSize, offset},
	})
	if err != nil {
		return nil, err
	}

	sqlite_query = `
		SELECT COUNT(*) FROM (
			SELECT 
				snapshot.id, 
				ROW_NUMBER() OVER (
					PARTITION by snapshot.barrel_id 
					ORDER BY snapshot.record_date DESC, snapshot.id DESC
				) AS snapshot_pos
			FROM item
			JOIN item_in_barrel AS ib ON ib.item_id = item.id
			JOIN storage_snapshot AS snapshot ON snapshot.id = ib.snapshot_id
			JOIN barrel ON barrel.id = snapshot.barrel_id
			WHERE item.normalized_name LIKE '%' || ? || '%'
			GROUP BY snapshot.id
		)
		WHERE snapshot_pos = 1 
	`
	err = sqlitex.Execute(conn, sqlite_query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			total = stmt.ColumnInt(0)
			return nil
		},
		Args: []any{normalized_query},
	})
	if err != nil {
		return nil, err
	}
	return &dto.PaginatedSnapshotSearchResponse{Items: snapshots, Total: total, Page: page, Limit: pageSize}, nil
}


func CreateItemInBarrel(conn *sqlite.Conn, item dto.DBItemInBarrel, c *gin.Context) error{
	_,span := telemetry.DTracer.Start(c.Request.Context(),"item_in_barrel.create.db")
	defer span.End()
	query := `
	INSERT INTO item_in_barrel (item_id, snapshot_id, quantity)
	VALUES (?,?,?)
	`
	err := sqlitex.Execute(conn,query,&sqlitex.ExecOptions{
		Args: []any{item.ItemId,item.SnapshotId,item.Quantity},
	})
	if err != nil{
		return err
	}
	return nil
}

func CreateItemsSnapshot(conn *sqlite.Conn, barrelId int, c *gin.Context) (*int, error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"snapshots.create.db")
	defer span.End()
	var snapshotId int
	query := `
		INSERT INTO storage_snapshot (barrel_id)
		VALUES (?)
		RETURNING id
	`
	err := sqlitex.Execute(conn, query, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			snapshotId = stmt.ColumnInt(0)
			return nil
		},
		Args: []any{barrelId},
	})
	if err != nil {
		return nil, err
	}
	return &snapshotId, err
}

func SnapshotExistsToday(conn *sqlite.Conn,c * gin.Context,barrelId int) (bool,error) {
	query := `SELECT EXISTS(
		SELECT 1 
		FROM storage_snapshot as snap
		WHERE date(snap.record_date) = date('now') AND snap.barrel_id = ?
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

func PostItemsInBarrel(conn *sqlite.Conn,items dto.SnapshotPost, c *gin.Context) (error) {
	_,span := telemetry.DTracer.Start(c.Request.Context(),"item_barrel.post.db")
	defer span.End()
	barrelId, err := GetBarrelByCords(conn,*items.X,*items.Y,*items.Z,c)
	if err != nil{
		return err;
	}
	if barrelId == nil{
		return misc.ErrNotFound;
	}
	isExists, err := SnapshotExistsToday(conn,c,*barrelId)
	if err != nil {
		return err
	}
	if isExists {
		return nil
	}
	snapshotId, err := CreateItemsSnapshot(conn, *barrelId,c)
	if err != nil {
		return nil
	}

	for _,v := range items.Items {
		id, err := GetOrCreateItem(conn,v.Name,c, &v.MinecraftId)
		if err != nil {
			continue
		}
		err = CreateItemInBarrel(conn, dto.DBItemInBarrel{ItemId: *id, SnapshotId: *snapshotId, Quantity: v.Quantity},c)
		if err != nil {
			return err
		}
	}
	return nil;
}