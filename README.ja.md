# testslim

**AIコーディングエージェント向けに、冗長なテスト・ビルドログを80〜95%圧縮する単一GoバイナリCLI**です。

Claude Code / Codex / Cursor / Gemini CLI に `go test -v`・`pytest -vv`・`jest`・`vitest`・`cargo test`・`playwright`・`gradle`・JUnit XML の生ログをそのまま渡すと、成功テストや `node_modules` のスタックトレースでコンテキストウィンドウが一瞬で消費されます。`testslim` は失敗したアサーションと原因箇所・サマリだけを抽出し、終了コードもそのまま維持します。

## インストールと使い方

```bash
# Homebrew（macOS / Linux）
brew install yuga-hashimoto/tap/testslim

# または Go
go install github.com/yuga-hashimoto/testslim/cmd/testslim@latest

# コマンドをラップ実行（終了コードを保持・失敗時のみ生ログを退避）
testslim --save-raw /tmp/last-test.log --save-raw-on-fail -- go test -v ./...
testslim -- npx vitest run
testslim -- cargo test
testslim -- pytest -vv

# パイプ入力・JUnit XML・JSON出力
cat reports/junit.xml | testslim --format junit
npm test 2>&1 | testslim --json

# Claude Code / Gemini CLI 向け自動圧縮 Hook 設定スニペット出力（jq不要）
testslim hook claude --print-config
testslim hook gemini --print-config

# ローカルの累計トークン削減量を確認・再現ベンチマークを実行
testslim stats
testslim bench
```

## 実測ベンチマーク（`testslim bench` で再現可能）

| シナリオ | フレームワーク | 行数（圧縮前 -> 後） | 推定トークン（圧縮前 -> 後） | 削減率 |
| :--- | :--- | ---: | ---: | ---: |
| Go (80 pass, 1 fail) | `go` | 164 -> 4 | ~1397 -> ~25 | **98.2%** |
| Vitest (60 files pass, 1 fail) | `vitest` | 70 -> 1 | ~848 -> ~22 | **97.4%** |
| Pytest (60 pass, 1 fail) | `pytest` | 75 -> 6 | ~978 -> ~45 | **95.4%** |
| Cargo (60 pass, 1 fail) | `cargo` | 75 -> 7 | ~639 -> ~71 | **88.9%** |
| JUnit XML (79 pass, 1 fail) | `junit` | 82 -> 5 | ~1549 -> ~33 | **97.9%** |

## 関連OSS

- [qa-skills](https://github.com/yuga-hashimoto/qa-skills) — QA・テスト設計向け Agent Skills 16種（Claude Code Plugin Marketplace 対応）
- [mobcli](https://github.com/yuga-hashimoto/mobcli) — Android ADB / iOS Simulator 向けトークン節約CLI
- [testlint-ai](https://github.com/yuga-hashimoto/testlint-ai) — AI生成テストの形骸化（テストシアター）を検出するリンター＆GitHub Action

## ライセンス

MIT
