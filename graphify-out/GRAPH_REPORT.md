# Graph Report - rbcomment (2026-08-21)

## Corpus Check

- 20 files · ~6,685 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary

- 165 nodes · 222 edges · 15 communities (12 shown, 3 thin omitted)
- Extraction: 94% EXTRACTED · 6% INFERRED · 0% AMBIGUOUS · INFERRED: 14 edges (avg confidence: 0.8)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)

- rbcomment Ruby版 PRD
- app.go
- parser.go
- Testing Guidelines
- Implementation Plan
- NewCommand
- TestDiscover
-
  9. 機能要件
- TestRunDiff
- rbcomment
- parser_test.go
- .quality/README.md
- SampleApp::Greeter
- github.com/goropikari/rbcomment
- GQM

## God Nodes (most connected - your core abstractions)

1. `rbcomment Ruby版 PRD` - 17 edges
2. `Testing Guidelines` - 12 edges
3. `runPaths()` - 11 edges
4. `NewCommand()` - 11 edges
5. `Implementation Plan` - 10 edges
6. `runDiff()` - 9 edges
7. `Run()` - 7 edges
8. `Discover()` - 7 edges
9. `9. 機能要件` - 7 edges
10. `File` - 6 edges

## Surprising Connections (you probably didn't know these)

- `main()` --calls--> `Run()` [INFERRED]
  cmd/rbcomment/main.go → internal/app/app.go
- `Run()` --calls--> `NewCommand()` [INFERRED]
  internal/app/app.go → internal/app/command.go
- `TestRunDiff()` --calls--> `Run()` [INFERRED]
  internal/app/app_test.go → internal/app/app.go
- `TestRunHelp()` --calls--> `Run()` [INFERRED]
  internal/app/app_test.go → internal/app/app.go
- `NewCommand()` --calls--> `runPaths()` [INFERRED]
  internal/app/command.go → internal/app/app.go

## Import Cycles

- None detected.

## Communities (15 total, 3 thin omitted)

### Community 0 - "rbcomment Ruby版 PRD"

Cohesion: 0.10
Nodes (20): 10. 制約と依存関係, 11. 成功指標, 12. リスクと例外, 13. リリース計画, 14. 未解決事項, 15. 前提, 16. 付録, 1. タイトル (+12 more)

### Community 1 - "app.go"

Cohesion: 0.18
Nodes (20): Options, main(), File, collectFiles(), excludedDir(), extractDiffFiles(), extractFiles(), Reader (+12 more)

### Community 2 - "parser.go"

Cohesion: 0.24
Nodes (14): associate(), codeContext(), collect(), commentText(), declarationKind(), excluded(), findTags(), groupComments() (+6 more)

### Community 3 - "Testing Guidelines"

Cohesion: 0.09
Nodes (20): Change size guidance (800 lines), Development, graphify, Pull Requests, Testing, Testing Guidelines, アサーション, エンドツーエンドテスト (+12 more)

### Community 4 - "Implementation Plan"

Cohesion: 0.18
Nodes (10): Acceptance and validation, Change size and staging, Change summary, Completion evidence, Decision gates, Implementation Plan, Implementation steps, Required route decision (+2 more)

### Community 5 - "NewCommand"

Cohesion: 0.24
Nodes (11): commandFlags, exitError, Command, split(), addFlags(), commandStatus(), diffArguments(), Reader (+3 more)

### Community 7 - "9. 機能要件"

Cohesion: 0.29
Nodes (7): 9.1 入力と走査, 9.2 コメント抽出, 9.3 シンボル関連付け, 9.4 JSONL出力, 9.5 設定とエラー, 9.6 Git差分, 9. 機能要件

### Community 8 - "TestRunDiff"

Cohesion: 0.60
Nodes (4): T, runGit(), TestRunDiff(), TestRunHelp()

### Community 9 - "rbcomment"

Cohesion: 0.25
Nodes (7): JSON Lines の主なフィールド, rbcomment, インストール, モード, 使い方, 設定, 開発

### Community 10 - "parser_test.go"

Cohesion: 0.60
Nodes (4): T, TestParseCommentBlocks(), TestParseModes(), TestParseRubyComments()

### Community 12 - "SampleApp::Greeter"

Cohesion: 0.24
Nodes (4): Greeter, SampleApp, SampleApp::Greeter, SampleApp::LoudGreeter

### Community 14 - "GQM"

Cohesion: 0.17
Nodes (11): G1: CLI契約の信頼性, G2: Ruby解析の正確性, G3: 保守可能な責任分離, G4: 安全な入力・エラー処理, G5: 検証可能なビルドと実行, GQM, rbcomment 品質モデル, 品質特性から証拠への対応 (+3 more)

## Knowledge Gaps

- **65 isolated node(s):** `github.com/goropikari/rbcomment`, `Change summary`, `Risk and decision analysis`, `Required route decision`, `Change size and staging` (+60 more)
  These have ≤1 connection - possible missing edges or undocumented components.
- **3 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions

_Questions this graph is uniquely positioned to answer:_

- **Why does `NewCommand()` connect `NewCommand` to `app.go`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Why does `rbcomment Ruby版 PRD` connect `rbcomment Ruby版 PRD` to `9. 機能要件`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **Why does `Run()` connect `app.go` to `TestRunDiff`, `NewCommand`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `runPaths()` (e.g. with `Discover()` and `Merge()`) actually correct?**
  _`runPaths()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **Are the 3 inferred relationships involving `NewCommand()` (e.g. with `Run()` and `runDiff()`) actually correct?**
  _`NewCommand()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/goropikari/rbcomment`, `Change summary`, `Risk and decision analysis` to the rest of the system?**
  _65 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `rbcomment Ruby版 PRD` be split into smaller, more focused modules?**
  _Cohesion score 0.09523809523809523 - nodes in this community are weakly interconnected._
