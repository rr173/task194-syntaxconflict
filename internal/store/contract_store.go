package store

import (
	"database/sql"
	"fmt"

	"task194-syntaxconflict/internal/model"
)

// CreateContract 插入解析契约。
func (d *DB) CreateContract(c *model.ParseContract) error {
	res, err := d.Handle.Exec(
		`INSERT INTO contracts (grammar_id, name, status, snapshot_json, snapshot_hash, published_at, superseded_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.GrammarID, c.Name, c.Status, c.Snapshot, c.SnapshotHash, c.PublishedAt, c.SupersededAt)
	if err != nil {
		return fmt.Errorf("insert contract: %w", err)
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

// GetContract 读取契约。
func (d *DB) GetContract(id int64) (*model.ParseContract, error) {
	row := d.Handle.QueryRow(
		`SELECT id, grammar_id, name, status, snapshot_json, snapshot_hash, published_at, superseded_at FROM contracts WHERE id=?`, id)
	var c model.ParseContract
	var publishedAt, supersededAt sql.NullString
	if err := row.Scan(&c.ID, &c.GrammarID, &c.Name, &c.Status, &c.Snapshot, &c.SnapshotHash,
		&publishedAt, &supersededAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound(fmt.Sprintf("contract %d", id))
		}
		return nil, err
	}
	c.PublishedAt = publishedAt.String
	c.SupersededAt = supersededAt.String
	return &c, nil
}

// ListContracts 列出契约。
func (d *DB) ListContracts(grammarID int64) ([]model.ParseContract, error) {
	rows, err := d.Handle.Query(
		`SELECT id, grammar_id, name, status, snapshot_json, snapshot_hash, published_at, superseded_at
		 FROM contracts WHERE grammar_id=? ORDER BY id`, grammarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ParseContract
	for rows.Next() {
		var c model.ParseContract
		var publishedAt, supersededAt sql.NullString
		if err := rows.Scan(&c.ID, &c.GrammarID, &c.Name, &c.Status, &c.Snapshot, &c.SnapshotHash,
			&publishedAt, &supersededAt); err != nil {
			return nil, err
		}
		c.PublishedAt = publishedAt.String
		c.SupersededAt = supersededAt.String
		out = append(out, c)
	}
	return out, rows.Err()
}

// UpdateContractStatus 更新契约状态。
func (d *DB) UpdateContractStatus(id int64, status model.ContractStatus, supersededAt string) error {
	_, err := d.Handle.Exec(`UPDATE contracts SET status=?, superseded_at=? WHERE id=?`, status, supersededAt, id)
	return err
}
