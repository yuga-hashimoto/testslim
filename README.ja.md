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

# Claude Code PreToolUse Hook 設定スニペット出力（jq不要・自動でテストコマンドを圧縮）
testslim hook claude --print-config
```

## 関連OSS

- [qa-skills](https://github.com/yuga-hashimoto/qa-skills) — QA・テスト設計向け Agent Skills 12種
- [mobcli](https://github.com/yuga-hashimoto/mobcli) — Android ADB / iOS Simulator 向けトークン節約CLI
- [testlint-ai](https://github.com/yuga-hashimoto/testlint-ai) — AI生成テストの形骸化（テストシアター）を検出するリンター＆GitHub Action

## ライセンス

MIT
