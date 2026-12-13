---
status: adopted
---

# フロントエンドを機能ごとの構成にする

## 背景

移行前のフロントエンドは `domain`・`application`・`infrastructure`・`presentation` の層で分けていた。しかし、業務上の最終判定は Backend が担い、Frontend の domain は画面案内用の純粋な計算が中心である。application に domain を呼び直すだけの処理や port をそのまま返す use case があり、層を分ける効果が小さい。

また、層ごとにファイルを分けたことで、同じ状態や API の型が重複し、同じ API に複数の adapter が作られ、キャッシュキーも揃わない箇所がある。`ApiUseCases` に多数の依存を注入しているが、多くは使われていない。テストでは MSW で HTTP を差し替えている。

画面の取得・操作と表示は、[コンテナとプレゼンテーショナル部品の ADR](2026-11-24-frontend-container-presentational.md) に従って分ける。この方針は維持する。

## 決定

Frontend は domain・application・infrastructure・presentation の層分けをやめ、機能（コンテキスト）ごとにまとめる。コンテキスト名は Backend と揃え、`identity`・`lending`・`compute`・`publication` を使う。操作履歴など横断的な機能には `operation` を使う。

目標の構成は次のとおり。

```text
frontend/
  main.tsx
  src/
    app/                       # Provider、ルート、レイアウト
    shell/                     # ページの枠、持ち主の参照、API エラー表示
    api/                       # Backend 通信、生成型、コンテキスト別 API
    features/
      <context>/
        <screen>/              # 1画面ごとの Container、Presentational、hook、関数、テスト
        *.ts                   # コンテキスト内で複数画面が使う関数や表示の対応表
    components/ui/             # 業務の意味を持たない見た目の部品
    lib/                       # 業務と無関係な汎用処理
```

- `main.tsx` は QueryClient と Router を作り、`App.tsx` を描く。`app/` は Provider、URL と Container の対応、ログイン確認・持ち主選択・メニュー、401/403/404 の行き先とエラーページを扱う。持ち主がいない状態は layout で一度だけ扱う。
- `api/client.ts` は openapi-fetch のラッパーと `ApiResult` を提供する。`api/schema.gen.ts` は OpenAPI からの生成型とする。`api/<context>.ts` は通信、通信型から画面用の値への変換、キャッシュキー、queryOptions をまとめ、1リソースにつき定義を一つにする。
- `features/<context>/<screen>/` は1画面の実装をまとめる。複数画面で使う純粋な関数や表示名・色の対応表はコンテキスト直下に置く。

### 書き分け

| 内容 | 置き場所 |
|---|---|
| API 呼び出し、通信型から画面用の値への変換、キャッシュキー | `api/<context>.ts` |
| 取得・操作の実行、画面遷移、複数取得のまとめ | `<Screen>Container.tsx`。長くなれば同じ画面フォルダーの `use*.ts` |
| 表示と読み込み中・失敗・空・通常の各状態 | `<Screen>Presentational.tsx`。props だけから描く |
| React に依存しない業務計算 | 画面専用なら画面フォルダー、複数画面で使うならコンテキスト直下 |
| コンテキストをまたぐ共通処理 | その概念の名前を持つ機能フォルダー（例: `features/operation/`） |
| 見た目の共通部品 | `components/ui/` |
| 業務と無関係な汎用処理（storage、clipboard、時刻など） | `lib/` |

業務ルールを汎用の utils / services / models に集めない。Frontend の domain 相当の計算は画面の案内に使う純粋な関数として機能内に置き、認可・上限の最終判定は Backend が行う。

### 依存の決まり

以下の依存方向を守り、dependency-cruiser で検査する。

- `*Presentational.tsx` は `api/`、react-router、TanStack Query、Container、`use*` を import しない。
- `components/ui/` は `features/`・`api/`・`app/`・`shell/` を import しない。
- `api/` は `features/`・`app/`・`shell/` を import しない。
- `app/` は画面を組み立てる。機能は共通の枠を `shell/` から使い、`app/` への依存を持たない。`shell/` は特定の機能に依存しない。
- `features/<A>/` は `features/<B>/` の内部を直接 import しない。コンテキスト間で共有する機能は `features/<B>/public.ts` から公開する。
- `lib/` は他のアプリ領域を import しない。

Backend と Worker は従来どおり DDD の層分けを維持する。E2E は利用者の操作と公開 API で検証し、製品内部の package を import しない。デザイントークン、共通 UI 部品の利用、Container / Presentational の分離は既存の決まりを維持する。

## 移行

旧構成から機能ごとの配置へ一括で移行した。移行とあわせて、dependency-cruiser に `presentational-uses-props-only`、`api-does-not-import-features`、`components-ui-stays-generic`、`features-*-uses-public-context-entries` などの検査を追加した。

## 結果

画面の近くで取得・表示・業務計算を追えるようになり、API 定義、型、キャッシュキーの重複を避けやすくなる。層をまたぐだけの薄いファイルと未使用の依存注入を減らせる。一方、移行中は二つの構成が共存するため、移行範囲と残作業を明確にする必要がある。

## 状態

採用

## 検討した案

- **4層構成を維持する** — Backend と用語や配置が揃うが、Frontend では層をまたぐ薄い処理と型の重複が残る。
- **画面ごとにすべてを閉じる** — 画面単位では追いやすいが、同じコンテキストの複数画面で業務関数や表示の対応表を共有しにくい。
