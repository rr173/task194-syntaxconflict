package automaton

import (
	"sort"

	"task194-syntaxconflict/internal/model"
)

// ProductionIndex 提供按左部索引产生式的能力。
type ProductionIndex struct {
	byLHS map[string][]model.Production
}

// NewProductionIndex 构造产生式索引。
func NewProductionIndex(prods []model.Production) *ProductionIndex {
	idx := &ProductionIndex{byLHS: map[string][]model.Production{}}
	for _, p := range prods {
		idx.byLHS[p.LHS] = append(idx.byLHS[p.LHS], p)
	}
	return idx
}

// Lookup 返回左部为 lhs 的全部产生式。
func (idx *ProductionIndex) Lookup(lhs string) []model.Production {
	return idx.byLHS[lhs]
}

// Closure 计算 LR 项集闭包：对点后是非终结符的项，把该非终结符的产生式（点在最前）加入集合，迭代至稳定。
func Closure(items *ItemSet, idx *ProductionIndex) *ItemSet {
	changed := true
	for changed {
		changed = false
		for _, it := range items.Items {
			if it.Dot >= len(it.Production.RHS) {
				continue
			}
			sym := it.Production.RHS[it.Dot]
			if sym.IsTerminal {
				continue
			}
			for _, p := range idx.Lookup(sym.Name) {
				if items.Add(AugmentedProduction{Production: p, Dot: 0}) {
					changed = true
				}
			}
		}
	}
	items.Sort()
	return items
}

// Goto 计算给定项集在读取符号 sym 后的转移项集（未闭包）。
func Goto(items *ItemSet, sym model.Symbol) *ItemSet {
	out := &ItemSet{}
	for _, it := range items.Items {
		if it.Dot < len(it.Production.RHS) {
			next := it.Production.RHS[it.Dot]
			if next.Name == sym.Name && next.IsTerminal == sym.IsTerminal {
				np := it
				np.Dot++
				out.Add(np)
			}
		}
	}
	return out
}

// Machine 是完整的 LR 自动机。
type Machine struct {
	States      []*ItemSet
	Transitions [][]Transition
	Index       *ProductionIndex
	Productions []model.Production
}

// Transition 表示状态 i 在符号 sym 上转移到状态 j。
type Transition struct {
	Symbol model.Symbol
	Target int
}

// Build 从增广产生式构造完整 LR(0) 自动机（含闭包状态）。
func Build(augmented model.Production, productions []model.Production) *Machine {
	idx := NewProductionIndex(productions)
	startSet := &ItemSet{}
	startSet.Add(AugmentedProduction{Production: augmented, Dot: 0})
	Closure(startSet, idx)

	m := &Machine{
		States:      []*ItemSet{startSet},
		Transitions: [][]Transition{},
		Index:       idx,
		Productions: productions,
	}
	// 状态编号映射
	seen := map[string]int{startSet.Signature(): 0}
	worklist := []int{0}

	for len(worklist) > 0 {
		cur := worklist[0]
		worklist = worklist[1:]
		// 扩展 transitions 表
		for len(m.Transitions) <= cur {
			m.Transitions = append(m.Transitions, nil)
		}
		items := m.States[cur]
		var targets []Transition
		for _, sym := range items.NextSymbols() {
			got := Goto(items, sym)
			if len(got.Items) == 0 {
				continue
			}
			Closure(got, idx)
			sig := got.Signature()
			target, ok := seen[sig]
			if !ok {
				target = len(m.States)
				seen[sig] = target
				m.States = append(m.States, got)
				worklist = append(worklist, target)
			}
			targets = append(targets, Transition{Symbol: sym, Target: target})
		}
		// 保证确定性：按符号排序
		sortTransitions(targets)
		m.Transitions[cur] = targets
	}
	return m
}

// Signature 返回状态签名（用于去重与持久化）。
func (s *ItemSet) Signature() string {
	keys := make([]string, 0, len(s.Items))
	for _, it := range s.Items {
		keys = append(keys, it.Key())
	}
	sort.Strings(keys)
	out := ""
	for _, k := range keys {
		out += k + "|"
	}
	return out
}

func sortTransitions(ts []Transition) {
	sort.Slice(ts, func(i, j int) bool {
		if ts[i].Symbol.Name == ts[j].Symbol.Name {
			return ts[i].Symbol.IsTerminal && !ts[j].Symbol.IsTerminal
		}
		return ts[i].Symbol.Name < ts[j].Symbol.Name
	})
}
