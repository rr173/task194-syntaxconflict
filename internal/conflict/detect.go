// Package conflict 检测 LR 自动机中的移进/归约与归约/归约冲突，并应用优先级消解。
package conflict

import (
	"sort"

	"task194-syntaxconflict/internal/automaton"
	"task194-syntaxconflict/internal/model"
)

// Candidate 是检测出的原始冲突（尚未应用优先级裁决）。
type Candidate struct {
	StateID       int
	Kind          model.ConflictKind
	OnSymbol      string
	ShiftProdID   int64
	ReduceProdIDs []int64
}

// Detector 负责在一个自动机上检测全部冲突。
type Detector struct {
	Machine     *automaton.Machine
	FirstFollow *automaton.FirstFollow
	Prods       []model.Production
	prodByID    map[int64]model.Production
}

// NewDetector 构造冲突检测器。
func NewDetector(m *automaton.Machine, ff *automaton.FirstFollow, prods []model.Production) *Detector {
	d := &Detector{
		Machine:     m,
		FirstFollow: ff,
		Prods:       prods,
		prodByID:    map[int64]model.Production{},
	}
	for _, p := range prods {
		d.prodByID[p.ID] = p
	}
	return d
}

// Detect 遍历全部状态，返回冲突候选列表。
func (d *Detector) Detect() []Candidate {
	var out []Candidate
	for sid, items := range d.Machine.States {
		// 该状态的移进符号集合与规约项集合
		shiftSymbols := map[string]bool{}
		reduceItems := []automaton.AugmentedProduction{}
		for _, it := range items.Items {
			if it.Dot < len(it.Production.RHS) {
				next := it.Production.RHS[it.Dot]
				if next.IsTerminal {
					shiftSymbols[next.Name] = true
				}
			} else {
				reduceItems = append(reduceItems, it)
			}
		}
		// 归约项的前瞻集合（SLR: FOLLOW(LHS)）
		reduceLookahead := map[int64]map[string]bool{}
		for _, it := range reduceItems {
			la := map[string]bool{}
			for t := range d.FirstFollow.FollowOf(it.Production.LHS) {
				la[t] = true
			}
			reduceLookahead[it.Production.ID] = la
		}
		// 归约/归约冲突：两个不同归约项的前瞻集合相交
		for i := 0; i < len(reduceItems); i++ {
			for j := i + 1; j < len(reduceItems); j++ {
				a, b := reduceItems[i], reduceItems[j]
				if a.Production.ID == b.Production.ID {
					continue
				}
				overlap := intersectKeys(reduceLookahead[a.Production.ID], reduceLookahead[b.Production.ID])
				if len(overlap) > 0 {
					for _, sym := range overlap {
						out = append(out, Candidate{
							StateID:       sid,
							Kind:          model.ConflictReduceReduce,
							OnSymbol:      sym,
							ReduceProdIDs: []int64{a.Production.ID, b.Production.ID},
						})
					}
				}
			}
		}
		// 移进/归约冲突：移进终结符落入某个归约项的前瞻集合
		for _, it := range reduceItems {
			for sym := range shiftSymbols {
				if reduceLookahead[it.Production.ID][sym] {
					out = append(out, Candidate{
						StateID:       sid,
						Kind:          model.ConflictShiftReduce,
						OnSymbol:      sym,
						ShiftProdID:   -1,
						ReduceProdIDs: []int64{it.Production.ID},
					})
				}
			}
		}
	}
	// 去重并排序
	seen := map[string]bool{}
	var uniq []Candidate
	for _, c := range out {
		key := conflictKey(c)
		if !seen[key] {
			seen[key] = true
			uniq = append(uniq, c)
		}
	}
	sort.Slice(uniq, func(i, j int) bool {
		if uniq[i].StateID != uniq[j].StateID {
			return uniq[i].StateID < uniq[j].StateID
		}
		if uniq[i].Kind != uniq[j].Kind {
			return uniq[i].Kind < uniq[j].Kind
		}
		return uniq[i].OnSymbol < uniq[j].OnSymbol
	})
	return uniq
}

func conflictKey(c Candidate) string {
	return itoa(c.StateID) + "|" + string(c.Kind) + "|" + c.OnSymbol + "|" + itoa64(c.ShiftProdID) + "|" + joinIDs(c.ReduceProdIDs)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

func joinIDs(ids []int64) string {
	ss := make([]string, 0, len(ids))
	for _, id := range ids {
		ss = append(ss, itoa64(id))
	}
	sort.Strings(ss)
	out := ""
	for _, s := range ss {
		out += s + ";"
	}
	return out
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b []byte
	for v > 0 {
		b = append([]byte{byte('0' + v%10)}, b...)
		v /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

func intersectKeys(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// PrioritizedConflict 是应用优先级规则后仍存在的冲突。
type PrioritizedConflict struct {
	Candidate       Candidate
	ResolvedByRule  bool
	ResolutionNote  string
}

// ResolveWithPriority 依据优先级规则判断候选冲突是否被消解。
// 优先级比较：移进终结符 vs 归约产生式右部最右终结符。
// 规则：先比较优先级数值，再按结合性（left→归约，right→移进，nonassoc→报错）。
func ResolveWithPriority(c Candidate, prods []model.Production, terms map[string]model.TerminalDecl) (bool, string) {
	if c.Kind == model.ConflictReduceReduce {
		return false, "reduce/reduce conflict cannot be resolved by precedence"
	}
	reduceProd, ok := findProd(prods, c.ReduceProdIDs[0])
	if !ok {
		return false, "reduce production not found"
	}
	lastT, ok := reduceProd.LastTerminal()
	if !ok {
		return false, "reduce production has no terminal for precedence"
	}
	shiftT, ok := terms[c.OnSymbol]
	if !ok {
		return false, "shift terminal has no precedence declaration"
	}
	reduceT, ok := terms[lastT.Name]
	if !ok {
		return false, "reduce terminal has no precedence declaration"
	}
	// precedence == 0 表示未声明优先级：冲突保留，交由人工裁决
	if shiftT.Precedence == 0 && reduceT.Precedence == 0 {
		return false, "no precedence declared (both zero): conflict kept"
	}
	if shiftT.Precedence > reduceT.Precedence {
		return true, "shift wins by precedence"
	}
	if shiftT.Precedence < reduceT.Precedence {
		return true, "reduce wins by precedence"
	}
	// 相等：结合性决定
	switch shiftT.Associativity {
	case "left":
		return true, "equal precedence, left-assoc prefers reduce"
	case "right":
		return true, "equal precedence, right-assoc prefers shift"
	case "nonassoc":
		return false, "equal precedence, nonassoc is an error (conflict kept)"
	default:
		return false, "no associativity declared"
	}
}

func findProd(prods []model.Production, id int64) (model.Production, bool) {
	for _, p := range prods {
		if p.ID == id {
			return p, true
		}
	}
	return model.Production{}, false
}

// Classify 给产生式打上冲突相关标记。
func Classify(prods []model.Production, conflictIDs map[int64]bool) {
	for i := range prods {
		if conflictIDs[prods[i].ID] {
			prods[i].Status = model.ProductionConflictRelated
		}
	}
}
