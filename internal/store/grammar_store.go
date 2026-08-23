package store

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"task194-syntaxconflict/internal/model"
)

// CreateGrammar 插入新语法。
func (d *DB) CreateGrammar(g *model.Grammar) error {
	termJSON, _ := json.Marshal(g.Terminals)
	prioJSON, _ := json.Marshal(g.PriorityRules)
	res, err := d.Handle.Exec(
		`INSERT INTO grammars (name, start_symbol, status, hash, version, terminals_json, priorities_json, constructed_at, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.Name, g.StartSymbol, g.Status, g.Hash, g.Version,
		string(termJSON), string(prioJSON), g.ConstructedAt, g.CreatedAt, g.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert grammar: %w", err)
	}
	g.ID, _ = res.LastInsertId()
	return nil
}

// GetGrammar 读取语法（含产生式）。
func (d *DB) GetGrammar(id int64) (*model.Grammar, error) {
	row := d.Handle.QueryRow(
		`SELECT id, name, start_symbol, status, hash, version, terminals_json, priorities_json, constructed_at, created_at, updated_at
		 FROM grammars WHERE id = ?`, id)
	var g model.Grammar
	var termJSON, prioJSON string
	var constructedAt sql.NullString
	if err := row.Scan(&g.ID, &g.Name, &g.StartSymbol, &g.Status, &g.Hash, &g.Version,
		&termJSON, &prioJSON, &constructedAt, &g.CreatedAt, &g.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("lookup grammar: %w", model.NewNotFound(fmt.Sprintf("grammar %d", id)))
		}
		return nil, err
	}
	g.ConstructedAt = constructedAt.String
	_ = json.Unmarshal([]byte(termJSON), &g.Terminals)
	_ = json.Unmarshal([]byte(prioJSON), &g.PriorityRules)
	prods, err := d.ListProductions(id)
	if err != nil {
		return nil, err
	}
	g.Productions = prods
	return &g, nil
}

// UpdateGrammar 更新语法字段（状态、哈希、时间戳等）。
func (d *DB) UpdateGrammar(g *model.Grammar) error {
	termJSON, _ := json.Marshal(g.Terminals)
	prioJSON, _ := json.Marshal(g.PriorityRules)
	_, err := d.Handle.Exec(
		`UPDATE grammars SET name=?, start_symbol=?, status=?, hash=?, version=?, terminals_json=?, priorities_json=?, constructed_at=?, updated_at=?
		 WHERE id=?`,
		g.Name, g.StartSymbol, g.Status, g.Hash, g.Version,
		string(termJSON), string(prioJSON), g.ConstructedAt, g.UpdatedAt, g.ID)
	if err != nil {
		return fmt.Errorf("update grammar: %w", err)
	}
	return nil
}

// ListGrammars 返回全部语法（不含产生式）。
func (d *DB) ListGrammars() ([]model.Grammar, error) {
	rows, err := d.Handle.Query(
		`SELECT id, name, start_symbol, status, hash, version, terminals_json, priorities_json, constructed_at, created_at, updated_at
		 FROM grammars ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Grammar
	for rows.Next() {
		var g model.Grammar
		var termJSON, prioJSON string
		var constructedAt sql.NullString
		if err := rows.Scan(&g.ID, &g.Name, &g.StartSymbol, &g.Status, &g.Hash, &g.Version,
			&termJSON, &prioJSON, &constructedAt, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		g.ConstructedAt = constructedAt.String
		_ = json.Unmarshal([]byte(termJSON), &g.Terminals)
		_ = json.Unmarshal([]byte(prioJSON), &g.PriorityRules)
		out = append(out, g)
	}
	return out, rows.Err()
}

// CreateProduction 插入产生式。
func (d *DB) CreateProduction(p *model.Production) error {
	rhsJSON, _ := json.Marshal(p.RHS)
	res, err := d.Handle.Exec(
		`INSERT INTO productions (grammar_id, lhs, rhs_json, idx, status) VALUES (?, ?, ?, ?, ?)`,
		p.GrammarID, p.LHS, string(rhsJSON), p.Index, p.Status)
	if err != nil {
		return fmt.Errorf("insert production: %w", err)
	}
	p.ID, _ = res.LastInsertId()
	return nil
}

// ListProductions 列出语法的全部产生式。
func (d *DB) ListProductions(grammarID int64) ([]model.Production, error) {
	rows, err := d.Handle.Query(
		`SELECT id, grammar_id, lhs, rhs_json, idx, status FROM productions WHERE grammar_id=? ORDER BY idx`, grammarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Production
	for rows.Next() {
		var p model.Production
		var rhsJSON string
		if err := rows.Scan(&p.ID, &p.GrammarID, &p.LHS, &rhsJSON, &p.Index, &p.Status); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(rhsJSON), &p.RHS)
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdateProductionStatus 更新产生式状态。
func (d *DB) UpdateProductionStatus(id int64, status model.ProductionStatus) error {
	_, err := d.Handle.Exec(`UPDATE productions SET status=? WHERE id=?`, status, id)
	return err
}
