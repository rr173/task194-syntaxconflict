package automaton

import "task194-syntaxconflict/internal/model"

// BuildAugmented 构造增广开始符号 S' -> S，并把它加入产生式列表开头。
// 返回增广产生式与完整产生式列表。
func BuildAugmented(start string, prods []model.Production) (model.Production, []model.Production) {
	aug := model.Production{
		ID:    -1,
		LHS:   start + "'",
		RHS:   []model.Symbol{model.NewNonTerminal(start)},
		Index: -1,
	}
	all := append([]model.Production{aug}, prods...)
	return aug, all
}
