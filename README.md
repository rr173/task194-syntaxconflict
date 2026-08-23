# task194-syntaxconflict 形式语法冲突最小反例诊断服务

面向语言工具链工程师的纯后端服务：登记上下文无关语法与优先级声明，构造 LR 分析状态集合，定位移进/归约与归约/归约冲突，并搜索能稳定触发该冲突的**最短 token 串反例**。通过验证的语法可发布为解析契约（冻结快照），后续修改自动产生新版本。

## 标准命令

```bash
export GO_BIN=/opt/homebrew/bin/go
export GOTOOLCHAIN=local

# 构建 / 静态检查 / 测试
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" test  ./...

# 端到端自检（不启动长驻服务，验证持久化与重启恢复后以 0 退出）
"$GO_BIN" run ./cmd/syntaxconflict --smoke-test

# 启动服务
"$GO_BIN" run ./cmd/syntaxconflict --addr :8904 --db syntaxconflict.db
```

## 核心业务闭环

1. **登记**：创建语法版本，声明终结符（优先级+结合性）、产生式与优先级规则。
2. **构造**：基于产生式构造增广文法的 LR 自动机（closure/goto 项集）。
3. **诊断**：检测移进/归约、归约/归约冲突，应用优先级消解，输出未消解冲突与受影响产生式。
4. **反例**：对每个未消解冲突执行 BFS 最短 token 串搜索（含预算与前沿持久化，可重启恢复）。
5. **裁决**：接受歧义 / 添加优先级 / 重写产生式。
6. **发布**：无冲突语法发布为解析契约（快照冻结，后续修改产生新版本，旧契约保持可查询）。

## 状态机

- 语法版本：`draft → constructing → conflicted / publishable → retired`
- 产生式：`valid / unreachable / left_recursive_risk / conflict_related / superseded`
- 冲突：`pending → counterexample_found → resolved / kept_ambiguous / cannot_minimize`
- 解析契约：`draft → published → superseded`

## API 入口（前缀 /api）

| 能力 | 入口 |
|---|---|
| 语法 CRUD | `POST/GET /api/grammars`、`GET /api/grammars/{id}`、`POST /api/grammars/{id}/retire` |
| 产生式 | `POST/GET /api/grammars/{id}/productions` |
| 终结符与优先级 | `POST/GET /api/grammars/{id}/terminals`、`POST/GET /api/grammars/{id}/priorities` |
| 状态构造 | `POST /api/grammars/{id}/construct`、`GET /api/grammars/{id}/states[/{sid}]` |
| 冲突与反例 | `GET /api/grammars/{id}/conflicts`、`GET /api/conflicts/{id}`、`POST /api/conflicts/{id}/search`、`GET /api/conflicts/{id}/counterexample` |
| 裁决 | `POST /api/conflicts/{id}/resolve`、`GET /api/grammars/{id}/resolutions` |
| 契约 | `POST /api/grammars/{id}/publish`、`GET /api/contracts`、`GET /api/contracts/{id}` |
| 差异与分析 | `GET /api/grammars/{id}/diff?base={id}`、`GET /api/grammars/{id}/analysis` |
| 运维 | `GET /api/stats`、`GET /api/health` |

## 持久化

SQLite（`modernc.org/sqlite` v1.52.0，纯 Go 驱动，CGO 无关）：grammars / productions / lr_states / conflicts / counterexamples / resolutions / search_frontiers / contracts。语法哈希用于复用构造结果；`--smoke-test` 会创建语法、构造、搜索反例、发布契约后关闭并重开数据库，验证重启恢复。
