// Package store 提供 SQLite 持久化：建表迁移与各实体的读写。
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB 是持久化句柄。
type DB struct {
	Handle *sql.DB
}

// Open 打开（或创建）SQLite 数据库并执行迁移。
func Open(path string) (*DB, error) {
	dsn := path
	if dsn == "" {
		dsn = ":memory:"
	}
	h, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	h.SetMaxOpenConns(1) // 串行化写，避免 SQLITE_BUSY
	if _, err := h.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		return nil, fmt.Errorf("enable WAL: %w", err)
	}
	if _, err := h.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	d := &DB{Handle: h}
	if err := d.migrate(); err != nil {
		_ = h.Close()
		return nil, err
	}
	return d, nil
}

// Close 关闭数据库。
func (d *DB) Close() error {
	if d.Handle == nil {
		return nil
	}
	return d.Handle.Close()
}

// migrate 执行幂等建表。
func (d *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS grammars (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			start_symbol TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			hash TEXT NOT NULL DEFAULT '',
			version INTEGER NOT NULL DEFAULT 1,
			terminals_json TEXT NOT NULL DEFAULT '[]',
			priorities_json TEXT NOT NULL DEFAULT '[]',
			constructed_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS productions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			grammar_id INTEGER NOT NULL,
			lhs TEXT NOT NULL,
			rhs_json TEXT NOT NULL,
			idx INTEGER NOT NULL,
			status TEXT NOT NULL DEFAULT 'valid'
		);`,
		`CREATE INDEX IF NOT EXISTS idx_productions_grammar ON productions(grammar_id);`,
		`CREATE TABLE IF NOT EXISTS lr_states (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			grammar_id INTEGER NOT NULL,
			state_id INTEGER NOT NULL,
			items_json TEXT NOT NULL,
			transitions_json TEXT NOT NULL
		);`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_lr_states_uniq ON lr_states(grammar_id, state_id);`,
		`CREATE TABLE IF NOT EXISTS conflicts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			grammar_id INTEGER NOT NULL,
			state_id INTEGER NOT NULL,
			kind TEXT NOT NULL,
			on_symbol TEXT NOT NULL,
			shift_prod_id INTEGER NOT NULL DEFAULT -1,
			reduce_prod_ids_json TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			counterexample_id INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_conflicts_grammar ON conflicts(grammar_id);`,
		`CREATE TABLE IF NOT EXISTS counterexamples (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			conflict_id INTEGER NOT NULL,
			grammar_id INTEGER NOT NULL,
			tokens_json TEXT NOT NULL,
			state_path_json TEXT NOT NULL,
			depth INTEGER NOT NULL,
			is_optimal INTEGER NOT NULL DEFAULT 0,
			is_verified INTEGER NOT NULL DEFAULT 0,
			budget_used INTEGER NOT NULL DEFAULT 0
		);`,
		`CREATE TABLE IF NOT EXISTS resolutions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			conflict_id INTEGER NOT NULL,
			grammar_id INTEGER NOT NULL,
			kind TEXT NOT NULL,
			detail TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS search_frontiers (
			conflict_id INTEGER PRIMARY KEY,
			grammar_id INTEGER NOT NULL,
			frontier_json TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS contracts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			grammar_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'draft',
			snapshot_json TEXT NOT NULL,
			snapshot_hash TEXT NOT NULL DEFAULT '',
			published_at TEXT,
			superseded_at TEXT
		);`,
		`CREATE INDEX IF NOT EXISTS idx_contracts_grammar ON contracts(grammar_id);`,
	}
	for _, s := range stmts {
		if _, err := d.Handle.Exec(s); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}
