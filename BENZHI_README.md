# BENZHI 评测说明 — task194-syntaxconflict

形式语法冲突最小反例诊断服务：构造 LR 自动机、定位移进/归约与归约/归约冲突、搜索最短触发 token 串、裁决与发布解析契约。

## 本地命令

```bash
GO_BIN=$(which go)
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local "$GO_BIN" test  ./...
"$GO_BIN" run ./cmd/syntaxconflict --smoke-test
```

## Docker 双架构

```bash
bash build_benzhi_docker.sh task194-syntaxconflict linux/amd64
bash build_benzhi_docker.sh task194-syntaxconflict linux/arm64
docker run --rm task194-syntaxconflict:latest --smoke-test
```

镜像 `CMD` 已设为 `--smoke-test`，`docker run` 时**不要**追加可执行路径参数（追加会被 flag 解析为位置参数，导致服务长驻）。

## --smoke-test 契约

真实执行端到端闭环并以退出码 0 结束：

1. 创建表达式语法 `expr-lang`（开始符号 `E`），声明终结符 `num + * ( )`（含优先级与结合性）。
2. 添加 4 条产生式：`E→E+E`、`E→E*E`、`E→(E)`、`E→num`。
3. 构造 LR 自动机 → 断言存在未消解冲突（二义文法必然产生移进/归约冲突），语法状态变为 `conflicted`。
4. 对首个冲突执行 BFS 最短反例搜索 → 断言非空、`optimal=true`。
5. 裁决接受歧义 → 重新构造 → 断言语法变为 `publishable`（优先级已消解冲突）。
6. 发布解析契约 `expr-contract-v1` → 校验快照哈希。
7. 重载语法并统计持久化记录 → 断言数据库中存在 1 条语法记录。

## 关键 API

- `POST /api/grammars` — 创建语法（`{"name":"g","start_symbol":"E"}`）
- `POST /api/grammars/{id}/productions` — 添加产生式（RHS 符号用 `T:` 前缀标记终结符）
- `POST /api/grammars/{id}/construct` — 构造自动机并检测冲突
- `POST /api/conflicts/{id}/search` — 最短反例搜索
- `POST /api/grammars/{id}/publish` — 发布契约（语法须为 `publishable`）
