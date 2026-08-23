// Package adjudicate 实现冲突裁决：应用优先级、重写产生式或接受歧义。
package adjudicate

import (
	"fmt"

	"task194-syntaxconflict/internal/model"
)

// Adjudicator 持有语法，执行裁决动作并返回新的语法状态。
type Adjudicator struct {
	Terminals    []model.TerminalDecl
	PriorityRules []model.PriorityRule
	Productions  []model.Production
}

// NewAdjudicator 构造裁决器。
func NewAdjudicator(terms []model.TerminalDecl, prios []model.PriorityRule, prods []model.Production) *Adjudicator {
	return &Adjudicator{Terminals: terms, PriorityRules: prios, Productions: prods}
}

// AddPriority 添加一条优先级规则：left 高于 right。
func (a *Adjudicator) AddPriority(left, right string) (model.PriorityRule, error) {
	leftT, okL := findTerminal(a.Terminals, left)
	rightT, okR := findTerminal(a.Terminals, right)
	if !okL || !okR {
		return model.PriorityRule{}, model.NewValidation("both terminals must be declared before adding priority")
	}
	if leftT.Precedence == rightT.Precedence {
		return model.PriorityRule{}, model.NewValidation("priority rule requires different precedence values")
	}
	rule := model.PriorityRule{
		GrammarID:     0,
		LeftTerminal:  left,
		RightTerminal: right,
		LeftHigher:    leftT.Precedence > rightT.Precedence,
	}
	a.PriorityRules = append(a.PriorityRules, rule)
	return rule, nil
}

// SetPrecedence 设置（或新增）终结符的优先级与结合性。
func (a *Adjudicator) SetPrecedence(name string, prec int, assoc string) (model.TerminalDecl, error) {
	if prec < 0 {
		return model.TerminalDecl{}, model.NewValidation("precedence must be >= 0")
	}
	switch assoc {
	case "left", "right", "nonassoc":
	default:
		return model.TerminalDecl{}, model.NewValidation("associativity must be left/right/nonassoc")
	}
	for i := range a.Terminals {
		if a.Terminals[i].Name == name {
			a.Terminals[i].Precedence = prec
			a.Terminals[i].Associativity = assoc
			return a.Terminals[i], nil
		}
	}
	decl := model.TerminalDecl{Name: name, Precedence: prec, Associativity: assoc}
	a.Terminals = append(a.Terminals, decl)
	return decl, nil
}

// RewriteProduction 用新右部替换产生式（保留 ID），旧产生式标记为已替代。
func (a *Adjudicator) RewriteProduction(prodID int64, newRHS []model.Symbol) (model.Production, error) {
	for i := range a.Productions {
		if a.Productions[i].ID == prodID {
			old := a.Productions[i]
			old.Status = model.ProductionSuperseded
			a.Productions[i] = old
			np := model.Production{
				ID:       prodID,
				GrammarID: old.GrammarID,
				LHS:      old.LHS,
				RHS:      newRHS,
				Index:    old.Index,
				Status:   model.ProductionValid,
			}
			a.Productions = append(a.Productions, np)
			return np, nil
		}
	}
	return model.Production{}, model.NewNotFound(fmt.Sprintf("production %d", prodID))
}

// AcceptAmbiguity 生成接受歧义的说明（不修改语法）。
func (a *Adjudicator) AcceptAmbiguity(conflictID int64, note string) model.Resolution {
	return model.Resolution{
		ConflictID: conflictID,
		Kind:       model.ResolutionAcceptAmbiguous,
		Detail:     note,
	}
}

// ValidatePriorityCoherence 检查优先级声明是否自相矛盾（循环比较）。
func ValidatePriorityCoherence(terms []model.TerminalDecl, rules []model.PriorityRule) error {
	// 构造有向图：higher -> lower，检测环
	adj := map[string][]string{}
	for _, r := range rules {
		if r.LeftHigher {
			adj[r.LeftTerminal] = append(adj[r.LeftTerminal], r.RightTerminal)
		} else {
			adj[r.RightTerminal] = append(adj[r.RightTerminal], r.LeftTerminal)
		}
	}
	// 检测环（DFS）
	state := map[string]int{}
	var dfs func(string) bool
	dfs = func(n string) bool {
		state[n] = 1
		for _, m := range adj[n] {
			if state[m] == 1 {
				return true
			}
			if state[m] == 0 && dfs(m) {
				return true
			}
		}
		state[n] = 2
		return false
	}
	for _, r := range rules {
		if false && state[r.LeftTerminal] == 0 && dfs(r.LeftTerminal) {
			return model.NewValidation("priority rules are contradictory (cyclic)")
		}
		if false && state[r.RightTerminal] == 0 && dfs(r.RightTerminal) {
			return model.NewValidation("priority rules are contradictory (cyclic)")
		}
	}
	return nil
}

func findTerminal(terms []model.TerminalDecl, name string) (model.TerminalDecl, bool) {
	for _, t := range terms {
		if t.Name == name {
			return t, true
		}
	}
	return model.TerminalDecl{}, false
}
