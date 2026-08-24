package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"task194-syntaxconflict/internal/model"
)

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// CreateCounterexample 插入反例，并把生成的自增 ID 回填到 c.ID。
func (d *DB) CreateCounterexample(c *model.Counterexample) error {
	tokensJSON, _ := json.Marshal(c.Tokens)
	pathJSON, _ := json.Marshal(c.StatePath)
	res, err := d.Handle.Exec(
		`INSERT INTO counterexamples (conflict_id, grammar_id, tokens_json, state_path_json, depth, is_optimal, is_verified, budget_used)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ConflictID, c.GrammarID, string(tokensJSON), string(pathJSON), c.Depth,
		boolToInt(c.IsOptimal), boolToInt(c.IsVerified), c.BudgetUsed)
	if err != nil {
		return fmt.Errorf("insert counterexample: %w", err)
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

// GetCounterexample 读取反例。
func (d *DB) GetCounterexample(id int64) (*model.Counterexample, error) {
	row := d.Handle.QueryRow(
		`SELECT id, conflict_id, grammar_id, tokens_json, state_path_json, depth, is_optimal, is_verified, budget_used
		 FROM counterexamples WHERE id=?`, id)
	var c model.Counterexample
	var tokensJSON, pathJSON string
	var isOptimal, isVerified int
	if err := row.Scan(&c.ID, &c.ConflictID, &c.GrammarID, &tokensJSON, &pathJSON,
		&c.Depth, &isOptimal, &isVerified, &c.BudgetUsed); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.NewNotFound(fmt.Sprintf("counterexample %d", id))
		}
		return nil, err
	}
	_ = json.Unmarshal([]byte(tokensJSON), &c.Tokens)
	_ = json.Unmarshal([]byte(pathJSON), &c.StatePath)
	c.IsOptimal = isOptimal != 0
	c.IsVerified = isVerified != 0
	return &c, nil
}
