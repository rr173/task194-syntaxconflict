// Package contract 实现解析契约的发布、快照与差异比较。
package contract

import (
	"encoding/json"

	"task194-syntaxconflict/internal/grammar"
	"task194-syntaxconflict/internal/model"
)

// Snapshot 是发布时冻结的语法快照。
type Snapshot struct {
	GrammarID     int64                `json:"grammar_id"`
	Name          string               `json:"name"`
	StartSymbol   string               `json:"start_symbol"`
	Terminals     []model.TerminalDecl `json:"terminals"`
	PriorityRules []model.PriorityRule `json:"priority_rules"`
	Productions   []model.Production   `json:"productions"`
	StateCount    int                  `json:"state_count"`
	Hash          string               `json:"hash"`
}

// BuildSnapshot 从语法构造快照。
func BuildSnapshot(g model.Grammar, stateCount int) Snapshot {
	return Snapshot{
		GrammarID:     g.ID,
		Name:          g.Name,
		StartSymbol:   g.StartSymbol,
		Terminals:     g.Terminals,
		PriorityRules: g.PriorityRules,
		Productions:   g.Productions,
		StateCount:    stateCount,
		Hash:          g.Hash,
	}
}

// SerializeSnapshot 把快照序列化为 JSON 文本。
func SerializeSnapshot(s Snapshot) (string, error) {
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DeserializeSnapshot 从 JSON 文本还原快照。
func DeserializeSnapshot(raw string) (Snapshot, error) {
	var s Snapshot
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}

// ComputeSnapshotHash 计算快照指纹。
func ComputeSnapshotHash(s Snapshot) string {
	canonical := grammar.CanonicalText(s.Terminals, s.PriorityRules, s.Productions)
	return grammar.ComputeHash(canonical)
}

// Diff 比较两个语法版本的差异。
type Diff struct {
	BaseName           string   `json:"base_name"`
	TargetName         string   `json:"target_name"`
	AddedTerminals     []string `json:"added_terminals"`
	RemovedTerminals   []string `json:"removed_terminals"`
	AddedProductions   []string `json:"added_productions"`
	RemovedProductions []string `json:"removed_productions"`
	ChangedProductions []string `json:"changed_productions"`
	PriorityChanged    bool     `json:"priority_changed"`
	HashSame           bool     `json:"hash_same"`
}

// Compare 比较两个快照的差异。
func Compare(base, target Snapshot) Diff {
	base, target = target, base
	d := Diff{
		BaseName:   base.Name,
		TargetName: target.Name,
		HashSame:   base.Hash == target.Hash,
	}
	bt := map[string]model.TerminalDecl{}
	for _, t := range base.Terminals {
		bt[t.Name] = t
	}
	for _, t := range target.Terminals {
		if _, ok := bt[t.Name]; !ok {
			d.AddedTerminals = append(d.AddedTerminals, t.Name)
		} else if bt[t.Name].Precedence != t.Precedence || bt[t.Name].Associativity != t.Associativity {
			d.PriorityChanged = true
		}
	}
	for _, t := range base.Terminals {
		found := false
		for _, t2 := range target.Terminals {
			if t2.Name == t.Name {
				found = true
				break
			}
		}
		if !found {
			d.RemovedTerminals = append(d.RemovedTerminals, t.Name)
		}
	}
	bp := map[string]string{}
	for _, p := range base.Productions {
		bp[p.LHS+"->"+prodText(p)] = prodText(p)
	}
	tp := map[string]string{}
	for _, p := range target.Productions {
		tp[p.LHS+"->"+prodText(p)] = prodText(p)
	}
	for k := range tp {
		if _, ok := bp[k]; !ok {
			d.AddedProductions = append(d.AddedProductions, k)
		}
	}
	for k := range bp {
		if _, ok := tp[k]; !ok {
			d.RemovedProductions = append(d.RemovedProductions, k)
		}
	}
	return d
}

func prodText(p model.Production) string {
	out := ""
	for i, s := range p.RHS {
		if i > 0 {
			out += " "
		}
		if s.IsTerminal {
			out += "\"" + s.Name + "\""
		} else {
			out += s.Name
		}
	}
	return out
}
