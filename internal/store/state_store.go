package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"task194-syntaxconflict/internal/model"
)

// SaveLRState 保存（或更新）一个 LR 状态。
func (d *DB) SaveLRState(s model.LRState) error {
	itemsJSON, err := json.Marshal(s.Items)
	if err != nil {
		return fmt.Errorf("marshal lr state items: %w", err)
	}
	transJSON, err := json.Marshal(s.Transitions)
	if err != nil {
		return fmt.Errorf("marshal lr state transitions: %w", err)
	}
	_, err = d.Handle.Exec(
		`INSERT INTO lr_states (grammar_id, state_id, items_json, transitions_json) VALUES (?, ?, ?, ?)
		 ON CONFLICT(grammar_id, state_id) DO UPDATE SET items_json=excluded.items_json, transitions_json=excluded.transitions_json`,
		s.GrammarID, s.ID, string(itemsJSON), string(transJSON))
	if err != nil {
		return fmt.Errorf("save lr state: %w", err)
	}
	return nil
}

// ListLRStates 列出语法的全部状态。
func (d *DB) ListLRStates(grammarID int64) ([]model.LRState, error) {
	rows, err := d.Handle.Query(
		`SELECT id, grammar_id, state_id, items_json, transitions_json FROM lr_states WHERE grammar_id=? ORDER BY state_id`, grammarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.LRState
	for rows.Next() {
		var s model.LRState
		var rowID int64
		var itemsJSON, transJSON string
		if err := rows.Scan(&rowID, &s.GrammarID, &s.ID, &itemsJSON, &transJSON); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(itemsJSON), &s.Items)
		_ = json.Unmarshal([]byte(transJSON), &s.Transitions)
		out = append(out, s)
	}
	return out, rows.Err()
}

// GetLRState 读取单个状态。
func (d *DB) GetLRState(grammarID int64, stateID int) (model.LRState, error) {
	row := d.Handle.QueryRow(
		`SELECT id, grammar_id, state_id, items_json, transitions_json FROM lr_states WHERE grammar_id=? AND state_id=?`,
		grammarID, stateID)
	var s model.LRState
	var rowID int64
	var itemsJSON, transJSON string
	if err := row.Scan(&rowID, &s.GrammarID, &s.ID, &itemsJSON, &transJSON); err != nil {
		if err == sql.ErrNoRows {
			return s, model.NewNotFound(fmt.Sprintf("lr state %d of grammar %d", stateID, grammarID))
		}
		return s, err
	}
	_ = json.Unmarshal([]byte(itemsJSON), &s.Items)
	_ = json.Unmarshal([]byte(transJSON), &s.Transitions)
	return s, nil
}

// ClearLRStates 清空语法的状态（重新构造时使用）。
func (d *DB) ClearLRStates(grammarID int64) error {
	_, err := d.Handle.Exec(`DELETE FROM lr_states WHERE grammar_id=?`, grammarID)
	return err
}
