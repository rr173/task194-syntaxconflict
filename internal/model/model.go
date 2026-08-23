package model

// GrammarStatus 描述语法版本的生命周期。
type GrammarStatus string

const (
	GrammarDraft        GrammarStatus = "draft"
	GrammarConstructing GrammarStatus = "constructing"
	GrammarConflicted   GrammarStatus = "conflicted"
	GrammarPublishable  GrammarStatus = "publishable"
	GrammarRetired      GrammarStatus = "retired"
)

// ProductionStatus 描述产生式在语法分析中的诊断状态。
type ProductionStatus string

const (
	ProductionValid             ProductionStatus = "valid"
	ProductionUnreachable       ProductionStatus = "unreachable"
	ProductionLeftRecursiveRisk ProductionStatus = "left_recursive_risk"
	ProductionConflictRelated   ProductionStatus = "conflict_related"
	ProductionSuperseded        ProductionStatus = "superseded"
)

// ConflictKind 描述分析冲突的类型。
type ConflictKind string

const (
	ConflictShiftReduce ConflictKind = "shift_reduce"
	ConflictReduceReduce ConflictKind = "reduce_reduce"
)

// ConflictStatus 描述冲突项的诊断生命周期。
type ConflictStatus string

const (
	ConflictPending             ConflictStatus = "pending"
	ConflictCounterexampleFound ConflictStatus = "counterexample_found"
	ConflictResolved            ConflictStatus = "resolved"
	ConflictKeptAmbiguous       ConflictStatus = "kept_ambiguous"
	ConflictCannotMinimize      ConflictStatus = "cannot_minimize"
)

// ResolutionKind 描述针对冲突的裁决动作。
type ResolutionKind string

const (
	ResolutionAddPriority     ResolutionKind = "add_priority"
	ResolutionRewrite         ResolutionKind = "rewrite"
	ResolutionAcceptAmbiguous ResolutionKind = "accept_ambiguous"
)

// ContractStatus 描述解析契约的状态。
type ContractStatus string

const (
	ContractDraft      ContractStatus = "draft"
	ContractPublished  ContractStatus = "published"
	ContractSuperseded ContractStatus = "superseded"
)

// Symbol 表示文法符号：终结符（terminal）或非终结符（nonterminal）。
type Symbol struct {
	IsTerminal bool   `json:"is_terminal"`
	Name       string `json:"name"`
}

// NewTerminal 构造终结符。
func NewTerminal(name string) Symbol {
	return Symbol{IsTerminal: true, Name: name}
}

// NewNonTerminal 构造非终结符。
func NewNonTerminal(name string) Symbol {
	return Symbol{IsTerminal: false, Name: name}
}

func (s Symbol) String() string {
	if s.IsTerminal {
		return s.Name
	}
	return s.Name
}

// Production 是一条产生式：LHS -> RHS。
type Production struct {
	ID       int64    `json:"id"`
	GrammarID int64   `json:"grammar_id"`
	LHS      string   `json:"lhs"`
	RHS      []Symbol `json:"rhs"`
	Index    int      `json:"index"`
	Status   ProductionStatus `json:"status"`
}

// Clone 深拷贝产生式。
func (p Production) Clone() Production {
	rhs := make([]Symbol, len(p.RHS))
	copy(rhs, p.RHS)
	p.RHS = rhs
	return p
}

// RHSIsEpsilon 判断产生式右部是否为空（epsilon 产生式）。
func (p Production) RHSIsEpsilon() bool {
	return len(p.RHS) == 0
}

// LastTerminal 返回右部最后一个终结符（若有）。
func (p Production) LastTerminal() (Symbol, bool) {
	for i := len(p.RHS) - 1; i >= 0; i-- {
		if p.RHS[i].IsTerminal {
			return p.RHS[i], true
		}
	}
	return Symbol{}, false
}

// TerminalDecl 终结符声明，附带优先级与结合性。
type TerminalDecl struct {
	Name          string `json:"name"`
	Precedence    int    `json:"precedence"`
	Associativity string `json:"associativity"` // left / right / nonassoc
}

// PriorityRule 优先级规则：left 高于或低于 right，或两者等价（用于结合性判定）。
type PriorityRule struct {
	ID           int64  `json:"id"`
	GrammarID    int64  `json:"grammar_id"`
	LeftTerminal string `json:"left_terminal"`
	RightTerminal string `json:"right_terminal"`
	LeftHigher   bool   `json:"left_higher"`
}

// Grammar 一个语法版本，包含终结符、优先级与产生式集合。
type Grammar struct {
	ID             int64         `json:"id"`
	Name           string        `json:"name"`
	StartSymbol    string        `json:"start_symbol"`
	Status         GrammarStatus `json:"status"`
	Hash           string        `json:"hash"`
	Version        int           `json:"version"`
	Terminals      []TerminalDecl `json:"terminals"`
	PriorityRules  []PriorityRule `json:"priority_rules"`
	Productions    []Production  `json:"productions"`
	ConstructedAt  string        `json:"constructed_at,omitempty"`
	CreatedAt      string        `json:"created_at"`
	UpdatedAt      string        `json:"updated_at"`
}

// LRItem 是 LR 项：产生式 + 点位置 + 前瞻符号集合。
type LRItem struct {
	ProductionID int64    `json:"production_id"`
	Dot          int      `json:"dot"`
	Lookaheads   []string `json:"lookaheads"`
}

// LRTransition 状态转移：读取符号后进入目标状态。
type LRTransition struct {
	Symbol   Symbol `json:"symbol"`
	TargetID int    `json:"target_id"`
}

// LRState 一个 LR 分析状态：状态编号 + 项集 + 转移表。
type LRState struct {
	ID         int            `json:"id"`
	GrammarID  int64          `json:"grammar_id"`
	Items      []LRItem       `json:"items"`
	Transitions []LRTransition `json:"transitions"`
}

// Conflict 描述一个分析冲突。
type Conflict struct {
	ID            int64          `json:"id"`
	GrammarID     int64          `json:"grammar_id"`
	StateID       int            `json:"state_id"`
	Kind          ConflictKind   `json:"kind"`
	OnSymbol      string         `json:"on_symbol"`
	ShiftProdID   int64          `json:"shift_production_id,omitempty"`
	ReduceProdIDs []int64        `json:"reduce_production_ids"`
	Status        ConflictStatus `json:"status"`
	CounterexampleID int64       `json:"counterexample_id,omitempty"`
	CreatedAt     string         `json:"created_at"`
}

// Counterexample 是最短反例：能触发冲突的最短 token 序列。
type Counterexample struct {
	ID          int64    `json:"id"`
	ConflictID  int64    `json:"conflict_id"`
	GrammarID   int64    `json:"grammar_id"`
	Tokens      []string `json:"tokens"`
	StatePath   []int    `json:"state_path"`
	Depth       int      `json:"depth"`
	IsOptimal   bool     `json:"is_optimal"`
	IsVerified  bool     `json:"is_verified"` // 是否验证为最短
	BudgetUsed  int      `json:"budget_used"`
}

// Resolution 是对冲突的裁决。
type Resolution struct {
	ID          int64          `json:"id"`
	ConflictID  int64          `json:"conflict_id"`
	GrammarID   int64          `json:"grammar_id"`
	Kind        ResolutionKind `json:"kind"`
	Detail      string         `json:"detail"`
	CreatedAt   string         `json:"created_at"`
}

// ParseContract 是发布后的解析契约：冻结语法快照。
type ParseContract struct {
	ID         int64          `json:"id"`
	GrammarID  int64          `json:"grammar_id"`
	Name       string         `json:"name"`
	Status     ContractStatus `json:"status"`
	Snapshot   string         `json:"snapshot"`
	SnapshotHash string       `json:"snapshot_hash"`
	PublishedAt string        `json:"published_at"`
	SupersededAt string       `json:"superseded_at,omitempty"`
}
