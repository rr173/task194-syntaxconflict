// Package grammar 提供语法登记、产生式解析、可达性与左递归分析以及语法指纹计算。
package grammar

import (
	"fmt"
	"sort"
	"strings"

	"task194-syntaxconflict/internal/model"
)

// TerminalSet 是终结符集合的辅助类型。
type TerminalSet map[string]model.TerminalDecl

// AddTerminal 添加终结符声明，重复添加以新声明为准。
func AddTerminal(ts TerminalSet, decl model.TerminalDecl) {
	ts[decl.Name] = decl
}

// Has 判断终结符是否已声明。
func Has(ts TerminalSet, name string) bool {
	_, ok := ts[name]
	return ok
}

// ValidateGrammar 校验语法登记的基本合法性。
func ValidateGrammar(name, start string) error {
	if strings.TrimSpace(name) == "" {
		return model.NewValidation("grammar name must not be empty")
	}
	if strings.TrimSpace(start) == "" {
		return model.NewValidation("start symbol must not be empty")
	}
	return nil
}

// ValidateProduction 校验产生式：左部非空、右部符号均已在终结符/非终结符集合中定义。
func ValidateProduction(p model.Production, terminals TerminalSet, nonTerminals map[string]bool) error {
	if strings.TrimSpace(p.LHS) == "" {
		return model.NewValidation("production LHS must not be empty")
	}
	if nonTerminals != nil && !nonTerminals[p.LHS] {
		return model.NewValidation("LHS symbol " + p.LHS + " is not a known nonterminal")
	}
	for i, s := range p.RHS {
		if strings.TrimSpace(s.Name) == "" {
			return model.NewValidation(fmt.Sprintf("RHS symbol at position %d is empty", i))
		}
		if s.IsTerminal && terminals != nil && !Has(terminals, s.Name) {
			return model.NewValidation("undefined terminal " + s.Name)
		}
	}
	return nil
}

// ParseProductionLine 把形如 "Expr -> Expr '+' Term" 或 "Expr ->" 的文本解析为产生式。
// 未加引号的符号视为非终结符，加引号的视为终结符。
func ParseProductionLine(line string, lineNo int) (model.Production, error) {
	arrow := strings.Index(line, "->")
	if arrow < 0 {
		return model.Production{}, model.NewValidation(
			fmt.Sprintf("line %d: missing '->' in production %q", lineNo, line))
	}
	lhs := strings.TrimSpace(line[:arrow])
	rhsText := strings.TrimSpace(line[arrow+2:])
	var rhs []model.Symbol
	if rhsText != "" && rhsText != "epsilon" && rhsText != "ε" {
		for _, tok := range strings.Fields(rhsText) {
			if strings.HasPrefix(tok, "\"") && strings.HasSuffix(tok, "\"") && len(tok) >= 2 {
				rhs = append(rhs, model.NewTerminal(tok[1:len(tok)-1]))
			} else {
				rhs = append(rhs, model.NewNonTerminal(tok))
			}
		}
	}
	return model.Production{LHS: lhs, RHS: rhs}, nil
}

// CollectNonTerminals 收集语法中出现的全部非终结符（含左部）。
func CollectNonTerminals(prods []model.Production) map[string]bool {
	nt := map[string]bool{}
	for _, p := range prods {
		nt[p.LHS] = true
		for _, s := range p.RHS {
			if !s.IsTerminal {
				nt[s.Name] = true
			}
		}
	}
	return nt
}

// ComputeReachability 从开始符号出发，标记可达的产生式；返回 (可达集合, 不可达产生式ID列表)。
func ComputeReachability(prods []model.Production, start string) (map[int64]bool, []int64) {
	byLHS := map[string][]model.Production{}
	for _, p := range prods {
		byLHS[p.LHS] = append(byLHS[p.LHS], p)
	}
	reachable := map[string]bool{}
	queue := []string{start}
	reachable[start] = true
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, p := range byLHS[cur] {
			for _, s := range p.RHS {
				if !s.IsTerminal && !reachable[s.Name] {
					reachable[s.Name] = true
					queue = append(queue, s.Name)
				}
			}
		}
	}
	prodReachable := map[int64]bool{}
	var unreachable []int64
	for _, p := range prods {
		if reachable[p.LHS] {
			prodReachable[p.ID] = true
		} else {
			unreachable = append(unreachable, p.ID)
		}
	}
	return prodReachable, unreachable
}

// LeftRecursionResult 是左递归检测的结果。
type LeftRecursionResult struct {
	Direct   []string `json:"direct"`
	Indirect []string `json:"indirect"`
	All      []string `json:"all"`
}

// DetectLeftRecursion 检测直接与间接左递归（图可达分析）。
// 返回发生左递归的非终结符列表。
func DetectLeftRecursion(prods []model.Production) LeftRecursionResult {
	edges := map[string][]string{}
	for _, p := range prods {
		for _, s := range p.RHS {
			if !s.IsTerminal {
				edges[p.LHS] = append(edges[p.LHS], s.Name)
			}
		}
	}
	allNT := map[string]bool{}
	for _, p := range prods {
		allNT[p.LHS] = true
	}
	var direct, indirect []string
	var all []string
	for nt := range allNT {
		// 直接左递归：存在产生式 A -> A ...
		for _, p := range prods {
			if p.LHS == nt && len(p.RHS) > 0 && !p.RHS[0].IsTerminal && p.RHS[0].Name == nt {
				direct = append(direct, nt)
				all = append(all, nt)
				break
			}
		}
		// 间接左递归：A =>+ A
		if !containsString(direct, nt) && reachesSelf(edges, nt, allNT) {
			indirect = append(indirect, nt)
			all = append(all, nt)
		}
	}
	sort.Strings(direct)
	sort.Strings(indirect)
	sort.Strings(all)
	return LeftRecursionResult{Direct: direct, Indirect: indirect, All: all}
}

func reachesSelf(edges map[string][]string, start string, universe map[string]bool) bool {
	visited := map[string]bool{}
	queue := []string{start}
	visited[start] = true
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, next := range edges[cur] {
			if next == start {
				return true
			}
			if universe[next] && !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return false
}

func containsString(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}

// CanonicalText 生成语法的规范文本表示（终结符按名称排序），用于指纹计算。
func CanonicalText(term []model.TerminalDecl, prios []model.PriorityRule, prods []model.Production) string {
	var sb strings.Builder
	terms := make([]string, 0, len(term))
	for _, t := range term {
		terms = append(terms, fmt.Sprintf("%s:%d:%s", t.Name, t.Precedence, t.Associativity))
	}
	sort.Strings(terms)
	sb.WriteString("terminals:")
	sb.WriteString(strings.Join(terms, ","))
	sb.WriteString("\npriorities:")
	var prioStrs []string
	for _, p := range prios {
		// 规范化为“高优先级>低优先级”，忽略 DB 的 ID/GrammarID 等无关字段。
		higher, lower := p.LeftTerminal, p.RightTerminal
		if !p.LeftHigher {
			higher, lower = p.RightTerminal, p.LeftTerminal
		}
		prioStrs = append(prioStrs, higher+">"+lower)
	}
	sort.Strings(prioStrs)
	sb.WriteString(strings.Join(prioStrs, ","))
	sb.WriteString("\nproductions:")
	var prodStrs []string
	for _, p := range prods {
		var rhs []string
		for _, s := range p.RHS {
			if s.IsTerminal {
				rhs = append(rhs, "\""+s.Name+"\"")
			} else {
				rhs = append(rhs, s.Name)
			}
		}
		prodStrs = append(prodStrs, p.LHS+"->"+strings.Join(rhs, " "))
	}
	sort.Strings(prodStrs)
	sb.WriteString(strings.Join(prodStrs, ";"))
	return sb.String()
}

// ComputeHash 计算语法指纹（FNV-1a 64 位十六进制）。
func ComputeHash(canonical string) string {
	h := uint64(14695981039346656037)
	for i := 0; i < len(canonical); i++ {
		h ^= uint64(canonical[i])
		h *= 1099511628211
	}
	return fmt.Sprintf("%016x", h)
}
