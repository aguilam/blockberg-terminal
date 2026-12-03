package main

import (
	"context"
	"fmt"

	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

const initScript = `
	PRAGMA foreign_keys = ON;
	PRAGMA busy_timeout = 5000;

	CREATE TABLE IF NOT EXISTS barrel(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		x INTEGER NOT NULL,
		y INTEGER NOT NULL,
		z INTEGER NOT NULL,
		UNIQUE(x,y,z)
	);

	CREATE TABLE IF NOT EXISTS item_type(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		normalized_name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS seller(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		minecraft_uuid TEXT,
		username TEXT NOT NULL,
		normalized_username TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS item(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		normalized_name TEXT NOT NULL,
		minecraft_id TEXT,
		type_id INTEGER REFERENCES item_type(id) ON DELETE SET NULL
	);

	CREATE TABLE IF NOT EXISTS barrel_item(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id INTEGER REFERENCES item(id) ON DELETE CASCADE,
		barrel_id INTEGER REFERENCES barrel(id) ON DELETE CASCADE,
		seller_id INTEGER REFERENCES seller(id) ON DELETE SET NULL,
		quantity INTEGER NOT NULL,
		barrel_text TEXT,
		price INTEGER NOT NULL,
		benefit_ratio REAL NOT NULL,
		record_date TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS storage_snapshot(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		barrel_id INTEGER REFERENCES barrel(id) ON DELETE CASCADE,
		record_date TEXT DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE TABLE IF NOT EXISTS item_in_barrel(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		item_id INTEGER REFERENCES item(id) ON DELETE CASCADE,
		snapshot_id INTEGER REFERENCES storage_snapshot(id) ON DELETE CASCADE,
		quantity INTEGER NOT NULL
	);
`

func InitDB(dbPath string) (*sqlitex.Pool, error) {
    pool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{
        Flags: sqlite.OpenReadWrite | sqlite.OpenCreate,
        PoolSize: 4,
    })
    if err != nil {
        return nil, fmt.Errorf("DB open error: %w", err)
    }

    conn, err := pool.Take(context.Background())
    if err != nil {
        pool.Close()
        return nil, fmt.Errorf("DB connection error: %w", err)
    }

    err = sqlitex.ExecScript(conn, initScript)

    pool.Put(conn)

    if err != nil {
        pool.Close()
        return nil, fmt.Errorf("ошибка инициализации схемы: %w", err)
    }

    return pool, nil
}