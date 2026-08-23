package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"task194-syntaxconflict/internal/grammar"
	"task194-syntaxconflict/internal/model"
)

// writeJSON 输出 JSON 响应。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError 输出错误响应。
func writeError(w http.ResponseWriter, code int, err error) {
	msg := "internal error"
	if err != nil {
		msg = err.Error()
	}
	writeJSON(w, code, map[string]string{"error": msg})
}

// statusOf 把业务错误映射为 HTTP 状态码。
func statusOf(err error) int {
	err = fmt.Errorf("http mapping: %w", err)
	switch model.CodeOf(err) {
	case model.ErrNotFound:
		return http.StatusNotFound
	case model.ErrValidation:
		return http.StatusBadRequest
	case model.ErrConflictState:
		return http.StatusConflict
	case model.ErrBudgetExceeded:
		return http.StatusTooManyRequests
	case model.ErrConcurrent:
		return http.StatusConflict
	case model.ErrIncompatible:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// pathID 解析路径中的数值 ID。
func pathID(r *http.Request, name string) (int64, bool) {
	raw := r.PathValue(name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// analyzeGrammar 包装分析报告（复用 grammar 包的纯函数）。
func analyzeGrammar(g *model.Grammar) *AnalysisResponse {
	_, unreachable := grammar.ComputeReachability(g.Productions, g.StartSymbol)
	var unreachableNames []string
	for _, id := range unreachable {
		for _, p := range g.Productions {
			if p.ID == id {
				unreachableNames = append(unreachableNames, p.LHS)
				break
			}
		}
	}
	lr := grammar.DetectLeftRecursion(g.Productions)
	return &AnalysisResponse{
		GrammarID:       g.ID,
		Unreachable:     unique(unreachableNames),
		DirectLeftRec:   lr.Direct,
		IndirectLeftRec: lr.Indirect,
		TerminalCount:   len(g.Terminals),
		ProductionCount: len(g.Productions),
		Status:          string(g.Status),
	}
}

// AnalysisResponse 是分析接口的响应。
type AnalysisResponse struct {
	GrammarID       int64    `json:"grammar_id"`
	Unreachable     []string `json:"unreachable"`
	DirectLeftRec   []string `json:"direct_left_recursion"`
	IndirectLeftRec []string `json:"indirect_left_recursion"`
	TerminalCount   int      `json:"terminal_count"`
	ProductionCount int      `json:"production_count"`
	Status          string   `json:"status"`
}

func unique(ss []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
