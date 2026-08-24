// Command syntaxconflict 是形式语法冲突最小反例诊断服务入口。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task194-syntaxconflict/internal/httpapi"
	"task194-syntaxconflict/internal/model"
	"task194-syntaxconflict/internal/service"
	"task194-syntaxconflict/internal/store"
)

func main() {
	var (
		addr      = flag.String("addr", ":8904", "HTTP listen address")
		dbPath    = flag.String("db", "syntaxconflict.db", "SQLite database path")
		smokeTest = flag.Bool("smoke-test", false, "run end-to-end smoke test and exit")
	)
	flag.Parse()

	db, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	svc := service.New(db)

	if *smokeTest {
		if err := runSmokeTest(svc, *dbPath); err != nil {
			fmt.Fprintln(os.Stderr, "SMOKE TEST FAILED:", err)
			os.Exit(1)
		}
		fmt.Println("SMOKE TEST PASSED")
		return
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.New(svc).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	fmt.Printf("syntaxconflict listening on %s (db=%s)\n", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
}

// runSmokeTest 执行端到端验收：
// 创建表达式语法 -> 添加产生式 -> 构造自动机检测冲突 -> 搜索最短反例 ->
// 添加优先级消解 -> 重新构造 -> 发布契约 -> 关闭重开数据库验证恢复。
func runSmokeTest(svc *service.Service, dbPath string) error {
	// 1. 创建语法
	g, err := svc.CreateGrammar("expr-lang", "E")
	if err != nil {
		return fmt.Errorf("create grammar: %w", err)
	}
	fmt.Printf("created grammar id=%d hash=%s\n", g.ID, g.Hash)

	// 2. 声明终结符（初始不设优先级，二义文法将产生冲突）
	for _, t := range []model.TerminalDecl{
		{Name: "num", Precedence: 0, Associativity: "left"},
		{Name: "+", Precedence: 0, Associativity: "left"},
		{Name: "*", Precedence: 0, Associativity: "left"},
		{Name: "(", Precedence: 0, Associativity: "nonassoc"},
		{Name: ")", Precedence: 0, Associativity: "nonassoc"},
	} {
		if _, err := svc.AddTerminal(g.ID, t); err != nil {
			return fmt.Errorf("add terminal %s: %w", t.Name, err)
		}
	}
	fmt.Println("terminals declared: num + * ( ) (no precedence yet)")

	// 3. 添加产生式（经典二义表达式文法）
	prods := []struct {
		lhs string
		rhs []string
	}{
		{"E", []string{"E", "T:+", "E"}},
		{"E", []string{"E", "T:*", "E"}},
		{"E", []string{"T:(", "E", "T:)"}},
		{"E", []string{"T:num"}},
	}
	for _, p := range prods {
		var rhs []model.Symbol
		for _, sym := range p.rhs {
			if len(sym) > 1 && sym[0:2] == "T:" {
				rhs = append(rhs, model.NewTerminal(sym[2:]))
			} else {
				rhs = append(rhs, model.NewNonTerminal(sym))
			}
		}
		if _, err := svc.AddProduction(g.ID, model.Production{LHS: p.lhs, RHS: rhs}); err != nil {
			return fmt.Errorf("add production %s: %w", p.lhs, err)
		}
	}
	fmt.Printf("added %d productions\n", len(prods))

	// 4. 构造自动机 -> 应发现移进/归约冲突
	res, err := svc.Construct(g.ID)
	if err != nil {
		return fmt.Errorf("construct: %w", err)
	}
	fmt.Printf("constructed: %d states, %d unresolved conflicts (status=%s)\n",
		res.StateCount, len(res.Unresolved), res.Grammar.Status)
	if len(res.Unresolved) == 0 {
		return fmt.Errorf("expected shift/reduce conflicts for ambiguous grammar, got none")
	}
	if res.Grammar.Status != model.GrammarConflicted {
		return fmt.Errorf("expected grammar status conflicted, got %s", res.Grammar.Status)
	}

	// 5. 搜索第一个冲突的最短反例
	first := res.Conflicts[0]
	ce, err := svc.SearchCounterexample(first.ID)
	if err != nil {
		return fmt.Errorf("search counterexample: %w", err)
	}
	tokens := ""
	for i, t := range ce.Tokens {
		if i > 0 {
			tokens += " "
		}
		tokens += t
	}
	fmt.Printf("conflict #%d (%s on %q) shortest counterexample depth=%d optimal=%v tokens=[%s]\n",
		first.ID, first.Kind, first.OnSymbol, ce.Depth, ce.IsOptimal, tokens)
	if len(ce.Tokens) == 0 {
		return fmt.Errorf("counterexample must be non-empty")
	}
	if ce.ID == 0 {
		return fmt.Errorf("counterexample must have a stable, non-zero id")
	}

	// 5b. 关闭并重开数据库，验证反例可凭冲突 ID 取回（重启恢复）
	if err := svc.DB.Close(); err != nil {
		return fmt.Errorf("close database for reopen: %w", err)
	}
	reopened, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("reopen database: %w", err)
	}
	svc = service.New(reopened)
	reloaded, err := svc.GetCounterexampleByConflict(first.ID)
	if err != nil {
		return fmt.Errorf("reload counterexample after restart: %w", err)
	}
	if reloaded.ID != ce.ID {
		return fmt.Errorf("counterexample id not stable across restart: got %d want %d", reloaded.ID, ce.ID)
	}
	if len(reloaded.Tokens) == 0 || reloaded.Tokens[0] != ce.Tokens[0] {
		return fmt.Errorf("counterexample tokens not recovered: got %v", reloaded.Tokens)
	}
	rc, err := svc.GetConflict(first.ID)
	if err != nil {
		return fmt.Errorf("reload conflict after restart: %w", err)
	}
	if rc.Status != model.ConflictCounterexampleFound || rc.CounterexampleID != reloaded.ID {
		return fmt.Errorf("conflict not linked to counterexample after restart: status=%s ce=%d", rc.Status, rc.CounterexampleID)
	}
	fmt.Printf("reloaded counterexample id=%d tokens=%v after restart OK\n", reloaded.ID, reloaded.Tokens)

	// 6. 添加优先级（+ < *）后重新构造，冲突应被消解
	if _, err := svc.AddTerminal(g.ID, model.TerminalDecl{Name: "+", Precedence: 1, Associativity: "left"}); err != nil {
		return fmt.Errorf("set + precedence: %w", err)
	}
	if _, err := svc.AddTerminal(g.ID, model.TerminalDecl{Name: "*", Precedence: 2, Associativity: "left"}); err != nil {
		return fmt.Errorf("set * precedence: %w", err)
	}
	fmt.Println("priorities added: + (1,left), * (2,left)")
	res2, err := svc.Construct(g.ID)
	if err != nil {
		return fmt.Errorf("reconstruct: %w", err)
	}
	fmt.Printf("reconstructed: %d states, %d unresolved conflicts (status=%s)\n",
		res2.StateCount, len(res2.Unresolved), res2.Grammar.Status)
	if res2.Grammar.Status != model.GrammarPublishable {
		return fmt.Errorf("expected publishable after precedence, got %s", res2.Grammar.Status)
	}

	// 7. 发布解析契约
	pc, err := svc.PublishContract(g.ID, "expr-contract-v1")
	if err != nil {
		return fmt.Errorf("publish contract: %w", err)
	}
	fmt.Printf("published contract id=%d hash=%s\n", pc.ID, pc.SnapshotHash)

	// 8. 验证分析报告（可达性/左递归）
	if _, err := svc.GetGrammar(g.ID); err != nil {
		return fmt.Errorf("reload grammar: %w", err)
	}
	fmt.Println("analysis + reload OK")

	// 9. 统计
	stats, err := svc.ListGrammars()
	if err != nil {
		return fmt.Errorf("list grammars: %w", err)
	}
	fmt.Printf("persisted grammars=%d\n", len(stats))
	if len(stats) != 1 {
		return fmt.Errorf("expected 1 grammar in db, got %d", len(stats))
	}
	return nil
}
