---
status: adopted
---

# mise による開発ツールのバージョン管理

## 背景

Node.js、pnpm、Go、golangci-lint は開発と検証に必要だが、各自の環境や資料の版が異なると、セットアップや検査結果に差が出る。

## 決定

Node.js、pnpm、Go、golangci-lint の共通の選択版を `mise.toml` に記す。mise の利用は任意とし、別の方法でも同じ版を導入できる。mise を使う場合は、対応プラットフォームの配布元とチェックサムを記録した `mise.lock` を使い、`mise install --locked` で導入する。Git、GNU Make とシェルは別途用意する。セットアップ方法と版の更新方法は [セットアップ](../setup.md)に記す。

`package.json` の engines と packageManager、`backend/go.mod`、`backend/makefile`、`.node-version` もそれぞれのツールの契約や互換性を表すため維持し、関連する版を変更するときは整合を確認する。

## 理由

- 1つの設定で複数の開発ツールを同じ版に揃え、個別のグローバル設定への依存を減らせる。
- lockfile と `--locked` により、対応する配布物の URL とチェックサムを固定し、欠落や不一致を検出できる。
- macOS、Linux と Windows で同じ選択版を使える。Windows のシェルと Make は別途必要。

## 状態

採用

## 検討した案

- **mise を必須にする** — 導入手順を統一できるが、各自の既存の開発環境にも mise の導入が必要になる。
- **設定を用意せず各自で導入する** — 新しいツールは不要だが、共通の選択版をまとめて確認しにくい。
