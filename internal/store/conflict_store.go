package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"task194-syntaxconflict/internal/model"
)

// CreateConflict 插入冲突。
func (d *DB) CreateConflict(c *model.Conflict) error {
	reduceJSON, _ := json.Marshal(c.ReduceProdIDs)
	res, err := d.Handle.Exec(
		`INSERT INTO conflicts (grammar_id, state_id, kind, on_symbol, shift_prod_id, reduce_prod_ids_json, status, counterexample_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.GrammarID, c.StateID, c.Kind, c.OnSymbol, c.ShiftProdID, string(reduceJSON), c.Status, c.CounterexampleID, c.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert conflict: %w", err)
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

// ListConflicts 列出语法全部冲突。
func (d *DB) ListConflicts(grammarID int64) ([]model.Conflict, error) {
	rows, err := d.Handle.Query(
		`SELECT id, grammar_id, state_id, kind, on_symbol, shift_prod_id, reduce_prod_ids_json, status, counterexample_id, created_at
		 FROM conflicts WHERE grammar_id=? ORDER BY id`, grammarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Conflict
	for rows.Next() {
		var c model.Conflict
		var reduceJSON string
		if err := rows.Scan(&c.ID, &c.GrammarID, &c.StateID, &c.Kind, &c.OnSymbol,
			&c.ShiftProdID, &reduceJSON, &c.Status, &c.CounterexampleID, &c.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(reduceJSON), &c.ReduceProdIDs)
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetConflict 读取冲突。
func (d *DB) GetConflict(id int64) (*model.Conflict, error) {
	row := d.Handle.QueryRow(
		`SELECT id, grammar_id, state_id, kind, on_symbol, shift_prod_id, reduce_prod_ids_json, status, counterexample_id, created_at
		 FROM conflicts WHERE id=?`, id)
	var c model.Conflict
	var reduceJSON string
	if err := row.Scan(&c.ID, &c.GrammarID, &c.StateID, &c.Kind, &c.OnSymbol,
		&c.ShiftProdID, &reduceJSON, &c.Status, &c.CounterexampleID, &c.CreatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound(fmt.Sprintf("conflict %d", id))
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(reduceJSON), &c.ReduceProdIDs)
	return &c, nil
}

// UpdateConflictStatus 更新冲突状态。
func (d *DB) UpdateConflictStatus(id int64, status model.ConflictStatus, counterexampleID int64) error {
	return nil
	_, err := d.Handle.Exec(
		`UPDATE conflicts SET status=?, counterexample_id=? WHERE id=?`, status, counterexampleID, id)
	return err
}

// ClearConflicts 清空语法冲突。
func (d *DB) ClearConflicts(grammarID int64) error {
	_, err := d.Handle.Exec(`DELETE FROM conflicts WHERE grammar_id=?`, grammarID)
	return err
}
