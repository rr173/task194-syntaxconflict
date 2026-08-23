package automaton

import "task194-syntaxconflict/internal/model"

// FirstFollow 计算非终结符的 FIRST 集与 FOLLOW 集（用于 SLR 前瞻判定）。
type FirstFollow struct {
	first   map[string]map[string]bool
	follow  map[string]map[string]bool
	epsNT   map[string]bool
	termSet map[string]bool
}

// NewFirstFollow 从产生式集合计算 FIRST/FOLLOW。
func NewFirstFollow(prods []model.Production, start string, terminals map[string]bool) *FirstFollow {
	ff := &FirstFollow{
		first:   map[string]map[string]bool{},
		follow:  map[string]map[string]bool{},
		epsNT:   map[string]bool{},
		termSet: terminals,
	}
	nonTerms := map[string]bool{}
	for _, p := range prods {
		nonTerms[p.LHS] = true
		ff.first[p.LHS] = map[string]bool{}
		ff.follow[p.LHS] = map[string]bool{}
	}
	// FIRST 迭代
	changed := true
	for changed {
		changed = false
		for _, p := range prods {
			allEps := true
			for _, s := range p.RHS {
				if s.IsTerminal {
					if !ff.first[p.LHS][s.Name] {
						ff.first[p.LHS][s.Name] = true
						changed = true
					}
					allEps = false
					break
				}
				for t := range ff.first[s.Name] {
					if !ff.first[p.LHS][t] {
						ff.first[p.LHS][t] = true
						changed = true
					}
				}
				if !ff.epsNT[s.Name] {
					allEps = false
					break
				}
			}
			if allEps && !ff.epsNT[p.LHS] {
				ff.epsNT[p.LHS] = true
				changed = true
			}
		}
	}
	// FOLLOW 迭代
	ff.follow[start][endMarker] = true
	changed = true
	for changed {
		changed = false
		for _, p := range prods {
			for i, s := range p.RHS {
				if s.IsTerminal {
					continue
				}
				rest := p.RHS[i+1:]
				restFirst := ff.firstOfSeq(rest)
				for t := range restFirst {
					if t == epsilonMarker {
						continue
					}
					if !ff.follow[s.Name][t] {
						ff.follow[s.Name][t] = true
						changed = true
					}
				}
				if allEpsilon(rest) {
					for t := range ff.follow[p.LHS] {
						if !ff.follow[s.Name][t] {
							ff.follow[s.Name][t] = true
							changed = true
						}
					}
				}
			}
		}
	}
	return ff
}

const (
	endMarker     = "$"
	epsilonMarker = "ε"
)

// firstOfSeq 计算符号序列的 FIRST 集合。
func (ff *FirstFollow) firstOfSeq(syms []model.Symbol) map[string]bool {
	out := map[string]bool{}
	allEps := true
	for _, s := range syms {
		if s.IsTerminal {
			out[s.Name] = true
			allEps = false
			break
		}
		for t := range ff.first[s.Name] {
			out[t] = true
		}
		if !ff.epsNT[s.Name] {
			allEps = false
			break
		}
	}
	if allEps {
		out[epsilonMarker] = true
	}
	return out
}

func allEpsilon(syms []model.Symbol) bool {
	for _, s := range syms {
		if s.IsTerminal {
			return false
		}
	}
	return true
}

// FirstOf 返回非终结符的 FIRST 集。
func (ff *FirstFollow) FirstOf(nt string) map[string]bool {
	return ff.first[nt]
}

// FollowOf 返回非终结符的 FOLLOW 集。
func (ff *FirstFollow) FollowOf(nt string) map[string]bool {
	return ff.follow[nt]
}

// IsEpsilonNT 判断非终结符是否可推导空串。
func (ff *FirstFollow) IsEpsilonNT(nt string) bool {
	return ff.epsNT[nt]
}
