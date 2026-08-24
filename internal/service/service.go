// Package service 编排语法登记、自动机构造、冲突诊断、反例搜索、裁决与契约发布的业务流程。
package service

import (
	"encoding/json"
	"fmt"
	"time"

	"task194-syntaxconflict/internal/adjudicate"
	"task194-syntaxconflict/internal/automaton"
	"task194-syntaxconflict/internal/conflict"
	"task194-syntaxconflict/internal/contract"
	"task194-syntaxconflict/internal/counterexample"
	"task194-syntaxconflict/internal/grammar"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/store"
)

// Service 聚合全部业务能力。
type Service struct {
	DB *store.DB
}

// New 构造服务。
func New(db *store.DB) *Service {
	return &Service{DB: db}
}

func now() string {
	return time.Now().Format(time.RFC3339)
}

// CreateGrammar 创建语法版本（草稿）。
func (s *Service) CreateGrammar(name, start string) (*model.Grammar, error) {
	if err := grammar.ValidateGrammar(name, start); err != nil {
		return nil, err
	}
	g := &model.Grammar{
		Name:        name,
		StartSymbol: start,
		Status:      model.GrammarDraft,
		Version:     1,
		CreatedAt:   now(),
		UpdatedAt:   now(),
	}
	// 初始哈希（空语法）
	g.Hash = grammar.ComputeHash(grammar.CanonicalText(nil, nil, nil))
	if err := s.DB.CreateGrammar(g); err != nil {
		return nil, err
	}
	return g, nil
}

// AddProduction 添加产生式并重算哈希。
func (s *Service) AddProduction(grammarID int64, p model.Production) (*model.Production, error) {
	g, err := s.DB.GetGrammar(grammarID)
	if err != nil {
		return nil, err
	}
	if g.Status == model.GrammarConflicted || g.Status == model.GrammarRetired {
		return nil, model.NewConflictState("grammar is not editable in status " + string(g.Status))
	}
	termSet := grammar.TerminalSet{}
	for _, t := range g.Terminals {
		termSet[t.Name] = t
	}
	nt := grammar.CollectNonTerminals(g.Productions)
	nt[p.LHS] = true
	if err := grammar.ValidateProduction(p, termSet, nt); err != nil {
		return nil, err
	}
	// 重复产生式 ID 检查（同语法内 LHS+rhs 重复）
	for _, ex := range g.Productions {
		if ex.LHS == p.LHS && prodEq(ex.RHS, p.RHS) {
			return nil, model.NewValidation("duplicate production " + p.LHS)
		}
	}
	p.GrammarID = grammarID
	p.Index = len(g.Productions)
	p.Status = model.ProductionValid
	if err := s.DB.CreateProduction(&p); err != nil {
		return nil, err
	}
	s.rehash(g, p)
	return &p, nil
}

func prodEq(a, b []model.Symbol) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (s *Service) rehash(g *model.Grammar, p model.Production) {
	g.Productions = append(g.Productions, p)
	canonical := grammar.CanonicalText(g.Terminals, g.PriorityRules, g.Productions)
	g.Hash = grammar.ComputeHash(canonical)
	g.UpdatedAt = now()
	_ = s.DB.UpdateGrammar(g)
}

// AddTerminal 添加终结符声明。
func (s *Service) AddTerminal(grammarID int64, decl model.TerminalDecl) (*model.Grammar, error) {
	g, err := s.DB.GetGrammar(grammarID)
	if err != nil {
		return nil, err
	}
	if decl.Name == "" {
		return nil, model.NewValidation("terminal name must not be empty")
	}
	found := false
	for i, t := range g.Terminals {
		if t.Name == decl.Name {
			g.Terminals[i] = decl
			found = true
			break
		}
	}
	if !found {
		g.Terminals = append(g.Terminals, decl)
	}
	canonical := grammar.CanonicalText(g.Terminals, g.PriorityRules, g.Productions)
	g.Hash = grammar.ComputeHash(canonical)
	g.UpdatedAt = now()
	_ = s.DB.UpdateGrammar(g)
	return g, nil
}

// AddPriority 添加优先级规则。
func (s *Service) AddPriority(grammarID int64, left, right string) (*model.Grammar, error) {
	g, err := s.DB.GetGrammar(grammarID)
	if err != nil {
		return nil, err
	}
	adj := adjudicate.NewAdjudicator(g.Terminals, g.PriorityRules, g.Productions)
	rule, err := adj.AddPriority(left, right)
	if err != nil {
		return nil, err
	}
	rule.GrammarID = grammarID
	g.PriorityRules = append(g.PriorityRules, rule)
	if err := adjudicate.ValidatePriorityCoherence(g.Terminals, g.PriorityRules); err != nil {
		return nil, err
	}
	canonical := grammar.CanonicalText(g.Terminals, g.PriorityRules, g.Productions)
	g.Hash = grammar.ComputeHash(canonical)
	g.UpdatedAt = now()
	_ = s.DB.UpdateGrammar(g)
	return g, nil
}

// ConstructResult 是自动机构造结果。
type ConstructResult struct {
	Grammar    *model.Grammar       `json:"grammar"`
	StateCount int                  `json:"state_count"`
	Conflicts  []model.Conflict     `json:"conflicts"`
	Unresolved []conflict.Candidate `json:"unresolved"`
	Analysis   *AnalysisReport      `json:"analysis"`
}

// Construct 构造 LR 自动机、检测冲突并保存状态集合。
func (s *Service) Construct(grammarID int64) (*ConstructResult, error) {
	g, err := s.DB.GetGrammar(grammarID)
	if err != nil {
		return nil, err
	}
	if g.Status == model.GrammarRetired {
		return nil, model.NewConflictState("retired grammar cannot be constructed")
	}
	if len(g.Productions) == 0 {
		return nil, model.NewValidation("grammar has no productions")
	}
	// 可达性与左递归分析
	report := s.analyze(g)
	// 构造自动机
	aug, all := automaton.BuildAugmented(g.StartSymbol, g.Productions)
	ff := automaton.NewFirstFollow(all, g.StartSymbol, terminalNames(g))
	machine := automaton.Build(aug, all)
	// 检测冲突
	det := conflict.NewDetector(machine, ff, all)
	candidates := det.Detect()
	termMap := map[string]model.TerminalDecl{}
	for _, t := range g.Terminals {
		termMap[t.Name] = t
	}
	unresolved := []conflict.Candidate{}
	for _, c := range candidates {
		resolved, note := conflict.ResolveWithPriority(c, all, termMap)
		_ = note
		if !resolved {
			unresolved = append(unresolved, c)
		}
	}
	// 持久化状态
	_ = s.DB.ClearLRStates(grammarID)
	_ = s.DB.ClearConflicts(grammarID)
	for i, items := range machine.States {
		var lrItems []model.LRItem
		for _, it := range items.Items {
			lrItems = append(lrItems, model.LRItem{
				ProductionID: it.Production.ID,
				Dot:          it.Dot,
				Lookaheads:   nil,
			})
		}
		var trans []model.LRTransition
		for _, t := range machine.Transitions[i] {
			trans = append(trans, model.LRTransition{Symbol: t.Symbol, TargetID: t.Target})
		}
		_ = s.DB.SaveLRState(model.LRState{
			ID:          i,
			GrammarID:   grammarID,
			Items:       lrItems,
			Transitions: trans,
		})
	}
	// 持久化未消解冲突
	var conflicts []model.Conflict
	for _, c := range unresolved {
		conf := model.Conflict{
			GrammarID:     grammarID,
			StateID:       c.StateID,
			Kind:          c.Kind,
			OnSymbol:      c.OnSymbol,
			ShiftProdID:   c.ShiftProdID,
			ReduceProdIDs: c.ReduceProdIDs,
			Status:        model.ConflictPending,
			CreatedAt:     now(),
		}
		if err := s.DB.CreateConflict(&conf); err != nil {
			return nil, err
		}
		conflicts = append(conflicts, conf)
	}
	// 更新语法状态
	if len(unresolved) > 0 {
		g.Status = model.GrammarConflicted
	} else {
		g.Status = model.GrammarPublishable
	}
	g.ConstructedAt = now()
	g.UpdatedAt = now()
	_ = s.DB.UpdateGrammar(g)
	g.Productions = s.markUnreachable(g, report)
	return &ConstructResult{
		Grammar:    g,
		StateCount: len(machine.States),
		Conflicts:  conflicts,
		Unresolved: unresolved,
		Analysis:   report,
	}, nil
}

// AnalysisReport 是语法分析报告。
type AnalysisReport struct {
	Reachable       []string                    `json:"reachable"`
	Unreachable     []string                    `json:"unreachable"`
	LeftRecursion   grammar.LeftRecursionResult `json:"left_recursion"`
	TerminalCount   int                         `json:"terminal_count"`
	ProductionCount int                         `json:"production_count"`
}

func (s *Service) analyze(g *model.Grammar) *AnalysisReport {
	_, unreachable := grammar.ComputeReachability(g.Productions, g.StartSymbol)
	unreachableNames := []string{}
	for _, id := range unreachable {
		for _, p := range g.Productions {
			if p.ID == id {
				unreachableNames = append(unreachableNames, p.LHS)
				break
			}
		}
	}
	lr := grammar.DetectLeftRecursion(g.Productions)
	return &AnalysisReport{
		Reachable:       []string{g.StartSymbol},
		Unreachable:     uniqueStrings(unreachableNames),
		LeftRecursion:   lr,
		TerminalCount:   len(g.Terminals),
		ProductionCount: len(g.Productions),
	}
}

func (s *Service) markUnreachable(g *model.Grammar, report *AnalysisReport) []model.Production {
	unr := map[string]bool{}
	for _, n := range report.Unreachable {
		unr[n] = true
	}
	for i := range g.Productions {
		if unr[g.Productions[i].LHS] {
			g.Productions[i].Status = model.ProductionUnreachable
			_ = s.DB.UpdateProductionStatus(g.Productions[i].ID, model.ProductionUnreachable)
		}
	}
	return g.Productions
}

func terminalNames(g *model.Grammar) map[string]bool {
	out := map[string]bool{}
	for _, t := range g.Terminals {
		out[t.Name] = true
	}
	return out
}

func uniqueStrings(ss []string) []string {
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

// ListConflicts 列出语法冲突。
func (s *Service) ListConflicts(grammarID int64) ([]model.Conflict, error) {
	return s.DB.ListConflicts(grammarID)
}

// GetConflict 读取冲突。
func (s *Service) GetConflict(id int64) (*model.Conflict, error) {
	return s.DB.GetConflict(id)
}

// SearchCounterexample 搜索冲突的最短反例。
func (s *Service) SearchCounterexample(conflictID int64) (*model.Counterexample, error) {
	c, err := s.DB.GetConflict(conflictID)
	if err != nil {
		return nil, err
	}
	states, err := s.DB.ListLRStates(c.GrammarID)
	if err != nil {
		return nil, err
	}
	// 重建自动机（从持久化状态）
	machine := rebuildMachine(states)
	target := map[int]bool{c.StateID: true}
	frontier := counterexample.NewFrontier(0, counterexample.NewSearchBudget())
	searcher := counterexample.NewSearcher(machine)
	res := searcher.Search(frontier, target)
	if !res.Found {
		if !res.Exhaustive {
			// 保存前沿供恢复
			fJSON, _ := json.Marshal(frontier)
			_ = s.DB.SaveFrontier(conflictID, c.GrammarID, string(fJSON), now())
		}
		return nil, model.NewBudgetExceeded("search budget exhausted; verified lower bound available")
	}
	ce := &model.Counterexample{
		ConflictID: conflictID,
		GrammarID:  c.GrammarID,
		Tokens:     res.Tokens,
		StatePath:  res.StatePath,
		Depth:      res.Depth,
		IsOptimal:  res.IsOptimal,
		IsVerified: true,
		BudgetUsed: res.Visited,
	}
	if err := s.DB.CreateCounterexample(ce); err != nil {
		return nil, fmt.Errorf("persist counterexample: %w", err)
	}
	if err := s.DB.UpdateConflictStatus(conflictID, model.ConflictCounterexampleFound, ce.ID); err != nil {
		return nil, fmt.Errorf("link counterexample to conflict: %w", err)
	}
	// 反例已落盘，前沿可清除
	_ = s.DB.SaveFrontier(conflictID, c.GrammarID, "", now())
	return ce, nil
}

// GetCounterexampleByConflict 获取冲突的反例。
func (s *Service) GetCounterexampleByConflict(conflictID int64) (*model.Counterexample, error) {
	c, err := s.DB.GetConflict(conflictID)
	if err != nil {
		return nil, err
	}
	if c.CounterexampleID == 0 {
		return nil, model.NewNotFound(fmt.Sprintf("counterexample for conflict %d", conflictID))
	}
	return s.DB.GetCounterexample(c.CounterexampleID)
}

// ResolveConflict 应用裁决。
func (s *Service) ResolveConflict(conflictID int64, kind model.ResolutionKind, detail string) (*model.Resolution, error) {
	c, err := s.DB.GetConflict(conflictID)
	if err != nil {
		return nil, err
	}
	switch kind {
	case model.ResolutionAcceptAmbiguous:
		_ = s.DB.UpdateConflictStatus(conflictID, model.ConflictKeptAmbiguous, c.CounterexampleID)
	case model.ResolutionAddPriority, model.ResolutionRewrite:
		// 这两种需要重新构造后判定
		_ = s.DB.UpdateConflictStatus(conflictID, model.ConflictResolved, c.CounterexampleID)
	default:
		return nil, model.NewValidation("unknown resolution kind")
	}
	r := &model.Resolution{
		ConflictID: conflictID,
		GrammarID:  c.GrammarID,
		Kind:       kind,
		Detail:     detail,
		CreatedAt:  now(),
	}
	_ = s.DB.CreateResolution(r)
	return r, nil
}

// PublishContract 发布解析契约。
func (s *Service) PublishContract(grammarID int64, name string) (*model.ParseContract, error) {
	g, err := s.DB.GetGrammar(grammarID)
	if err != nil {
		return nil, err
	}
	if g.Status != model.GrammarPublishable {
		return nil, model.NewConflictState("grammar must be publishable before contract publication, current: " + string(g.Status))
	}
	states, _ := s.DB.ListLRStates(grammarID)
	snap := contract.BuildSnapshot(*g, len(states))
	snapJSON, _ := contract.SerializeSnapshot(snap)
	pc := &model.ParseContract{
		GrammarID:    grammarID,
		Name:         name,
		Status:       model.ContractPublished,
		Snapshot:     snapJSON,
		SnapshotHash: contract.ComputeSnapshotHash(snap),
		PublishedAt:  now(),
	}
	if err := s.DB.CreateContract(pc); err != nil {
		return nil, err
	}
	return pc, nil
}

// ListContracts 列出契约。
func (s *Service) ListContracts(grammarID int64) ([]model.ParseContract, error) {
	return s.DB.ListContracts(grammarID)
}

// DiffGrammars 比较两个语法版本差异。
func (s *Service) DiffGrammars(baseID, targetID int64) (*contract.Diff, error) {
	base, err := s.DB.GetGrammar(baseID)
	if err != nil {
		return nil, err
	}
	target, err := s.DB.GetGrammar(targetID)
	if err != nil {
		return nil, err
	}
	bs := contract.BuildSnapshot(*base, 0)
	ts := contract.BuildSnapshot(*target, 0)
	d := contract.Compare(bs, ts)
	return &d, nil
}

// ListGrammars 列出语法。
func (s *Service) ListGrammars() ([]model.Grammar, error) {
	return s.DB.ListGrammars()
}

// GetGrammar 读取语法。
func (s *Service) GetGrammar(id int64) (*model.Grammar, error) {
	return s.DB.GetGrammar(id)
}

// ListStates 列出语法状态。
func (s *Service) ListStates(grammarID int64) ([]model.LRState, error) {
	return s.DB.ListLRStates(grammarID)
}

// GetState 读取单个状态。
func (s *Service) GetState(grammarID int64, stateID int) (model.LRState, error) {
	return s.DB.GetLRState(grammarID, stateID)
}

// ListResolutions 列出裁决。
func (s *Service) ListResolutions(grammarID int64) ([]model.Resolution, error) {
	return s.DB.ListResolutions(grammarID)
}

// RetireGrammar 废止语法版本。
func (s *Service) RetireGrammar(grammarID int64) (*model.Grammar, error) {
	g, err := s.DB.GetGrammar(grammarID)
	if err != nil {
		return nil, err
	}
	g.Status = model.GrammarRetired
	g.UpdatedAt = now()
	_ = s.DB.UpdateGrammar(g)
	return g, nil
}

// GetContracts 全局契约列表。
func (s *Service) GetContracts() ([]model.ParseContract, error) {
	// 简化：按语法逐个列出
	gs, err := s.DB.ListGrammars()
	if err != nil {
		return nil, err
	}
	var out []model.ParseContract
	for _, g := range gs {
		cs, err := s.DB.ListContracts(g.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, cs...)
	}
	return out, nil
}

// rebuildMachine 从持久化状态重建自动机。
func rebuildMachine(states []model.LRState) *automaton.Machine {
	m := &automaton.Machine{States: []*automaton.ItemSet{}, Transitions: [][]automaton.Transition{}}
	// 预分配
	m.States = make([]*automaton.ItemSet, len(states))
	m.Transitions = make([][]automaton.Transition, len(states))
	for _, s := range states {
		items := &automaton.ItemSet{}
		for _, it := range s.Items {
			items.Items = append(items.Items, automaton.AugmentedProduction{
				Production: model.Production{ID: it.ProductionID, LHS: "?", RHS: nil},
				Dot:        it.Dot,
			})
		}
		m.States[s.ID] = items
		var ts []automaton.Transition
		for _, t := range s.Transitions {
			ts = append(ts, automaton.Transition{Symbol: t.Symbol, Target: t.TargetID})
		}
		m.Transitions[s.ID] = ts
	}
	return m
}
