# testslim

**AIコーディングエージェント向けに、冗長なテスト・ビルドログを80〜95%圧縮する単一GoバイナリCLI**です。

Claude Code / Codex / Cursor / Gemini CLI に `go test -v`・`pytest -vv`・`jest`・`playwright`・`gradle` の生ログをそのまま渡すと、成功テストや `node_modules` のスタックトレースでコンテキストウィンドウが一瞬で消費されます。`testslim` は失敗したアサーションと原因箇所・サマリだけを抽出し、終了コードもそのまま維持します。

## インストールと使い方

```bash
# Homebrew（macOS / Linux）
brew install yuga-hashimoto/tap/testslim

# または Go
go install github.com/yuga-hashimoto/testslim/cmd/testslim@latest

# コマンドをラップ実行（終了コードを保持）
testslim -- go test -v ./...
testslim -- pytest -vv
testslim -- ./gradlew testDebugUnitTest

# パイプ入力・JSON出力
npm test 2>&1 | testslim --json
```

## ライセンス

MIT
