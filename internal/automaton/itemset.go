// Package automaton 实现 LR 分析状态集合的构造：closure、goto 与完整自动机。
package automaton

import (
	"sort"

	"task194-syntaxconflict/internal/model"
)

// AugmentedProduction 是增广产生式（左部为增广开始符号）。
type AugmentedProduction struct {
	Production model.Production
	Dot        int
}

// Key 返回 LR 项的唯一键（用于去重）。
func (p AugmentedProduction) Key() string {
	s := p.Production.LHS + "->"
	for i, sym := range p.Production.RHS {
		if i == p.Dot {
			s += "."
		}
		s += sym.Name + ","
	}
	if p.Dot >= len(p.Production.RHS) {
		s += "."
	}
	return s
}

// ItemSet 是 LR 项的集合（去重后的有序列表）。
type ItemSet struct {
	Items []AugmentedProduction
}

// Add 添加一个 LR 项，重复则忽略；返回是否新增。
func (s *ItemSet) Add(it AugmentedProduction) bool {
	k := it.Key()
	for _, x := range s.Items {
		if x.Key() == k {
			return false
		}
	}
	s.Items = append(s.Items, it)
	return true
}

// Equal 判断两个项集是否相等。
func (s *ItemSet) Equal(other *ItemSet) bool {
	if len(s.Items) != len(other.Items) {
		return false
	}
	for _, a := range s.Items {
		found := false
		for _, b := range other.Items {
			if a.Key() == b.Key() {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// Sort 按 Key 排序，保证状态表示稳定。
func (s *ItemSet) Sort() {
	sort.Slice(s.Items, func(i, j int) bool {
		return s.Items[i].Key() < s.Items[j].Key()
	})
}

// NextSymbols 返回点符号后紧随的符号集合（非终结符用于闭包）。
func (s *ItemSet) NextSymbols() []model.Symbol {
	seen := map[string]bool{}
	var out []model.Symbol
	for _, it := range s.Items {
		if it.Dot < len(it.Production.RHS) {
			sym := it.Production.RHS[it.Dot]
			if !seen[sym.Name] {
				seen[sym.Name] = true
				out = append(out, sym)
			}
		}
	}
	return out
}
