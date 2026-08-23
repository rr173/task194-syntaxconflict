package store

import (
	"database/sql"

	"task194-syntaxconflict/internal/model"
)

// CreateResolution 插入裁决。
func (d *DB) CreateResolution(r *model.Resolution) error {
	res, err := d.Handle.Exec(
		`INSERT INTO resolutions (conflict_id, grammar_id, kind, detail, created_at) VALUES (?, ?, ?, ?, ?)`,
		r.ConflictID, r.GrammarID, r.Kind, r.Detail, r.CreatedAt)
	if err != nil {
		return err
	}
	r.ID, _ = res.LastInsertId()
	return nil
}

// ListResolutions 列出语法全部裁决。
func (d *DB) ListResolutions(grammarID int64) ([]model.Resolution, error) {
	rows, err := d.Handle.Query(
		`SELECT id, conflict_id, grammar_id, kind, detail, created_at FROM resolutions WHERE grammar_id=? ORDER BY id`, grammarID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Resolution
	for rows.Next() {
		var r model.Resolution
		if err := rows.Scan(&r.ID, &r.ConflictID, &r.GrammarID, &r.Kind, &r.Detail, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SaveFrontier 保存搜索前沿（用于重启恢复）。
func (d *DB) SaveFrontier(conflictID int64, grammarID int64, frontierJSON string, updatedAt string) error {
	_, err := d.Handle.Exec(
		`INSERT INTO search_frontiers (conflict_id, grammar_id, frontier_json, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(conflict_id) DO UPDATE SET frontier_json=excluded.frontier_json, updated_at=excluded.updated_at`,
		conflictID, grammarID, frontierJSON, updatedAt)
	if err != nil {
		return err
	}
	return nil
}

// GetFrontier 读取搜索前沿。
func (d *DB) GetFrontier(conflictID int64) (string, bool, error) {
	row := d.Handle.QueryRow(`SELECT frontier_json FROM search_frontiers WHERE conflict_id=?`, conflictID)
	var raw string
	if err := row.Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return "", false, nil
		}
		return "", false, err
	}
	return raw, true, nil
}
