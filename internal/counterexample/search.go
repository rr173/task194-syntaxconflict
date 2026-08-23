// Package counterexample 实现最短反例搜索：在 LR 自动机上以 BFS 寻找触发冲突状态的最短 token 串。
package counterexample

import (
	"sort"

	"task194-syntaxconflict/internal/automaton"
)

// SearchBudget 是反例搜索的预算与进度。
type SearchBudget struct {
	MaxStates  int `json:"max_states"`
	Visited    int `json:"visited"`
	MaxDepth   int `json:"max_depth"`
	Exhaustive bool `json:"exhaustive"`
}

// NewSearchBudget 构造默认预算：最多访问 20000 个状态，深度上限 64。
func NewSearchBudget() *SearchBudget {
	return &SearchBudget{MaxStates: 20000, MaxDepth: 64}
}

// FrontierNode 是 BFS 前沿中的一个节点。
type FrontierNode struct {
	StateID int      `json:"state_id"`
	Tokens  []string `json:"tokens"`
	Path    []int    `json:"path"`
	Depth   int      `json:"depth"`
}

// Frontier 是可持久化的 BFS 前沿。
type Frontier struct {
	Nodes       []FrontierNode `json:"nodes"`
	Visited     int            `json:"visited"`
	Budget      *SearchBudget  `json:"budget"`
	Initial     int            `json:"initial_state"`
	TargetState int            `json:"target_state,omitempty"`
	Found       bool           `json:"found"`
	Optimal     bool           `json:"optimal"`
}

// NewFrontier 构造初始前沿（从初始状态出发）。
func NewFrontier(initialState int, budget *SearchBudget) *Frontier {
	return &Frontier{
		Nodes:   []FrontierNode{{StateID: initialState, Tokens: nil, Path: []int{initialState}, Depth: 0}},
		Budget:  budget,
		Initial: initialState,
	}
}

// Searcher 执行 BFS 最短反例搜索。
type Searcher struct {
	Machine *automaton.Machine
}

// NewSearcher 构造搜索器。
func NewSearcher(m *automaton.Machine) *Searcher {
	return &Searcher{Machine: m}
}

// SearchResult 是一次搜索的完整结果。
type SearchResult struct {
	Found       bool
	Tokens      []string
	StatePath   []int
	Depth       int
	IsOptimal   bool
	Exhaustive  bool
	Visited     int
	TargetState int
}

// Search 从前沿继续 BFS，直到找到目标状态或预算耗尽。
// 终结符边推进 token 串（token 深度+1）；非终结符边仅推进状态路径（不增加 token 深度）。
// 按 token 深度分层扩展，保证首次命中即为最短 token 串。
// targetStates 是含冲突的状态集合；budget 控制访问上限。
func (s *Searcher) Search(f *Frontier, targetStates map[int]bool) SearchResult {
	visited := map[int]bool{}
	for _, n := range f.Nodes {
		visited[n.StateID] = true
	}
	queue := make([]FrontierNode, 0, len(f.Nodes))
	queue = append(queue, f.Nodes...)
	count := f.Visited
	exhaustive := true
	initial := f.Initial

	// 按 token 深度分层：cur 层与 next 层
	cur := queue
	next := []FrontierNode{}

	for len(cur) > 0 || len(next) > 0 {
		if len(cur) == 0 {
			cur = next
			next = []FrontierNode{}
		}
		if count >= f.Budget.MaxStates {
			exhaustive = false
			break
		}
		node := cur[0]
		cur = cur[1:]
		count++
		if targetStates[node.StateID] && node.StateID != initial {
			f.Found = true
			f.Optimal = true // 分层 BFS 保证最短 token 串
			f.TargetState = node.StateID
			f.Nodes = []FrontierNode{node}
			f.Visited = count
			return SearchResult{
				Found:       true,
				Tokens:      node.Tokens,
				StatePath:   node.Path,
				Depth:       node.Depth,
				IsOptimal:   true,
				Exhaustive:  exhaustive,
				Visited:     count,
				TargetState: node.StateID,
			}
		}
		if node.Depth >= f.Budget.MaxDepth {
			continue
		}
		trans := s.Machine.Transitions[node.StateID]
		for _, t := range trans {
			if visited[t.Target] {
				continue
			}
			visited[t.Target] = true
			np := make([]int, len(node.Path)+1)
			copy(np, node.Path)
			np[len(node.Path)] = t.Target
			if t.Symbol.IsTerminal {
				nt := make([]string, len(node.Tokens)+1)
				copy(nt, node.Tokens)
				nt[len(node.Tokens)] = t.Symbol.Name
				next = append(next, FrontierNode{
					StateID: t.Target,
					Tokens:  nt,
					Path:    np,
					Depth:   node.Depth + 1,
				})
			} else {
				// 非终结符边：不增加 token 深度，留在当前层
				cur = append(cur, FrontierNode{
					StateID: t.Target,
					Tokens:  node.Tokens,
					Path:    np,
					Depth:   node.Depth,
				})
			}
		}
	}
	// 预算耗尽：保存当前前沿供后续恢复
	f.Visited = count
	f.Nodes = append(append([]FrontierNode{}, cur...), next...)
	f.ExhaustiveCheck()
	return SearchResult{
		Found:      false,
		IsOptimal:  false,
		Exhaustive: exhaustive,
		Visited:    count,
	}
}

// ExhaustiveCheck 更新 Exhaustive 标记。
func (f *Frontier) ExhaustiveCheck() {
	f.Budget.Exhaustive = len(f.Nodes) == 0
}

// Remaining 返回剩余可访问状态数。
func (f *Frontier) Remaining() int {
	return f.Budget.MaxStates - f.Visited
}

// SortedTokens 返回排序后的 token 串（用于输出稳定）。
func SortedTokens(tokens []string) []string {
	out := make([]string, len(tokens))
	copy(out, tokens)
	sort.Strings(out)
	return out
}

// TokensText 把 token 串序列化为可读文本。
func TokensText(tokens []string) string {
	out := ""
	for i, t := range tokens {
		if i > 0 {
			out += " "
		}
		out += t
	}
	return out
}
