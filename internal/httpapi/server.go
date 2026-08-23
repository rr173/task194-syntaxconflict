// Package httpapi 提供 HTTP 接口，路由前缀 /api。
package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
)

// Server 是 HTTP 服务。
type Server struct {
	svc *service.Service
	mux *http.ServeMux
}

// New 构造 HTTP 服务并注册全部路由。
func New(svc *service.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.routes()
	return s
}

// Handler 返回 HTTP handler。
func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /api/grammars", s.handleCreateGrammar)
	s.mux.HandleFunc("GET /api/grammars", s.handleListGrammars)
	s.mux.HandleFunc("GET /api/grammars/{id}", s.handleGetGrammar)
	s.mux.HandleFunc("POST /api/grammars/{id}/productions", s.handleAddProduction)
	s.mux.HandleFunc("GET /api/grammars/{id}/productions", s.handleListProductions)
	s.mux.HandleFunc("POST /api/grammars/{id}/terminals", s.handleAddTerminal)
	s.mux.HandleFunc("GET /api/grammars/{id}/terminals", s.handleListTerminals)
	s.mux.HandleFunc("POST /api/grammars/{id}/priorities", s.handleAddPriority)
	s.mux.HandleFunc("GET /api/grammars/{id}/priorities", s.handleListPriorities)
	s.mux.HandleFunc("POST /api/grammars/{id}/construct", s.handleConstruct)
	s.mux.HandleFunc("GET /api/grammars/{id}/states", s.handleListStates)
	s.mux.HandleFunc("GET /api/grammars/{id}/states/{sid}", s.handleGetState)
	s.mux.HandleFunc("GET /api/grammars/{id}/conflicts", s.handleListConflicts)
	s.mux.HandleFunc("GET /api/grammars/{id}/resolutions", s.handleListResolutions)
	s.mux.HandleFunc("GET /api/grammars/{id}/analysis", s.handleAnalysis)
	s.mux.HandleFunc("POST /api/grammars/{id}/publish", s.handlePublish)
	s.mux.HandleFunc("POST /api/grammars/{id}/retire", s.handleRetire)
	s.mux.HandleFunc("GET /api/grammars/{id}/diff", s.handleDiff)
	s.mux.HandleFunc("GET /api/conflicts/{id}", s.handleGetConflict)
	s.mux.HandleFunc("POST /api/conflicts/{id}/search", s.handleSearch)
	s.mux.HandleFunc("GET /api/conflicts/{id}/counterexample", s.handleGetCounterexample)
	s.mux.HandleFunc("POST /api/conflicts/{id}/resolve", s.handleResolve)
	s.mux.HandleFunc("GET /api/contracts", s.handleListAllContracts)
	s.mux.HandleFunc("GET /api/contracts/{id}", s.handleGetContract)
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
}

func (s *Server) handleCreateGrammar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		StartSymbol string `json:"start_symbol"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid request body"))
		return
	}
	g, err := s.svc.CreateGrammar(req.Name, req.StartSymbol)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) handleListGrammars(w http.ResponseWriter, r *http.Request) {
	gs, err := s.svc.ListGrammars()
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, gs)
}

func (s *Server) handleGetGrammar(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	g, err := s.svc.GetGrammar(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) handleAddProduction(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	var req struct {
		LHS string   `json:"lhs"`
		RHS []string `json:"rhs"` // 符号列表，前缀 "T:" 表示终结符
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid request body"))
		return
	}
	var rhs []model.Symbol
	for _, sym := range req.RHS {
		if strings.HasPrefix(sym, "T:") {
			rhs = append(rhs, model.NewTerminal(strings.TrimPrefix(sym, "T:")))
		} else {
			rhs = append(rhs, model.NewNonTerminal(sym))
		}
	}
	p, err := s.svc.AddProduction(id, model.Production{LHS: req.LHS, RHS: rhs})
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleListProductions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	g, err := s.svc.GetGrammar(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g.Productions)
}

func (s *Server) handleAddTerminal(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	var req model.TerminalDecl
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid request body"))
		return
	}
	g, err := s.svc.AddTerminal(id, req)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g.Terminals)
}

func (s *Server) handleListTerminals(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	g, err := s.svc.GetGrammar(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g.Terminals)
}

func (s *Server) handleAddPriority(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	var req struct {
		Left  string `json:"left"`
		Right string `json:"right"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid request body"))
		return
	}
	g, err := s.svc.AddPriority(id, req.Left, req.Right)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g.PriorityRules)
}

func (s *Server) handleListPriorities(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	g, err := s.svc.GetGrammar(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g.PriorityRules)
}

func (s *Server) handleConstruct(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	res, err := s.svc.Construct(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	res.Grammar.Status = model.GrammarDraft
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleListStates(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	states, err := s.svc.ListStates(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, states)
}

func (s *Server) handleGetState(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	sid, err := strconv.Atoi(r.PathValue("sid"))
	if err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid state id"))
		return
	}
	st, err := s.svc.GetState(id, sid)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleListConflicts(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	cs, err := s.svc.ListConflicts(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func (s *Server) handleListResolutions(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	rs, err := s.svc.ListResolutions(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, rs)
}

func (s *Server) handleAnalysis(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	g, err := s.svc.GetGrammar(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	report := analyzeGrammar(g)
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) handlePublish(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid request body"))
		return
	}
	if req.Name == "" {
		req.Name = "contract-" + strconv.FormatInt(id, 10)
	}
	pc, err := s.svc.PublishContract(id, req.Name)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, pc)
}

func (s *Server) handleRetire(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	g, err := s.svc.RetireGrammar(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid grammar id"))
		return
	}
	baseStr := r.URL.Query().Get("base")
	baseID, err := strconv.ParseInt(baseStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid base grammar id"))
		return
	}
	d, err := s.svc.DiffGrammars(baseID, id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleGetConflict(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid conflict id"))
		return
	}
	c, err := s.svc.GetConflict(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid conflict id"))
		return
	}
	ce, err := s.svc.SearchCounterexample(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, ce)
}

func (s *Server) handleGetCounterexample(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid conflict id"))
		return
	}
	ce, err := s.svc.GetCounterexampleByConflict(id)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, ce)
}

func (s *Server) handleResolve(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid conflict id"))
		return
	}
	var req struct {
		Kind   string `json:"kind"`
		Detail string `json:"detail"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid request body"))
		return
	}
	res, err := s.svc.ResolveConflict(id, model.ResolutionKind(req.Kind), req.Detail)
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) handleListAllContracts(w http.ResponseWriter, r *http.Request) {
	cs, err := s.svc.GetContracts()
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	writeJSON(w, http.StatusOK, cs)
}

func (s *Server) handleGetContract(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r, "id")
	if !ok {
		writeError(w, http.StatusBadRequest, model.NewValidation("invalid contract id"))
		return
	}
	// 契约按语法聚合，这里按 ID 查找
	cs, err := s.svc.GetContracts()
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	for _, c := range cs {
		if c.ID == id {
			writeJSON(w, http.StatusOK, c)
			return
		}
	}
	writeError(w, http.StatusNotFound, model.NewNotFound("contract"))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	gs, err := s.svc.ListGrammars()
	if err != nil {
		writeError(w, statusOf(err), err)
		return
	}
	stats := map[string]any{
		"grammar_count":       len(gs),
		"conflict_count":      0,
		"contract_count":      0,
		"production_count":    0,
		"publishable_count":   0,
		"conflicted_count":    0,
		"retired_count":       0,
	}
	for _, g := range gs {
		stats["production_count"] = stats["production_count"].(int) + len(g.Productions)
		switch g.Status {
		case model.GrammarPublishable:
			stats["publishable_count"] = stats["publishable_count"].(int) + 1
		case model.GrammarConflicted:
			stats["conflicted_count"] = stats["conflicted_count"].(int) + 1
		case model.GrammarRetired:
			stats["retired_count"] = stats["retired_count"].(int) + 1
		}
	}
	writeJSON(w, http.StatusOK, stats)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
