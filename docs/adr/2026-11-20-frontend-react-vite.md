---

## status: adopted

Frontend の層分けは一部置換済み。詳細は [フロントエンドを機能ごとの構成にする ADR](2026-12-13-frontend-feature-structure.md)。React と Vite を使う決定は維持する。

# 管理画面は React と Vite で作る

## 背景

管理画面（貸し手・借り手）の UI フレームワークが未定だった（#23）。リポジトリには次の前提がある。

- 型検査は TypeScript 7 で行い、TypeScript 7 の compiler API を道具から呼び出さない（[開発ツール](../tooling.md)）。compiler API が必要な道具は、TypeScript 5 と一緒に別の workspace に分けている（`tools/api`）。
- 画面のビルド結果は Go の1つのバイナリに埋め込んで配る（D-52）。サーバー側の描画は使わない。
- Biome は nursery を含む全ルールを error とする（D-01）。Frontend の目標構成と依存方向は [機能ごとの構成の ADR](2026-12-13-frontend-feature-structure.md) に従う。
- 5人・約12週で、AI を使って実装する（[チーム開発の進め方](../development-plan.md)）。
- 画面の仕様は [画面ごとの仕様](../architecture/screens.md)、見た目の決まりは [UI の決まり](../architecture/ui-guidelines.md) と「PeppeSteak デザインシステム」にある。

## 決定

管理画面は React と Vite で、TSX を使った静的な SPA として作る。型検査はルートの TypeScript 7 の `tsc` で行い、ビルドは Vite で行う。画面の切り替えはブラウザの履歴で行い、`/console/` 以下に置く。

## 理由

- React の TSX は TypeScript 7 の `tsc` だけで型検査できる。Vue と Svelte は、テンプレートの型検査に専用の道具（`vue-tsc`、`svelte-check`）が要る。これらは TypeScript の compiler API に依存するため、TypeScript 5 の workspace を別に持つか、テンプレートの型検査をあきらめることになる。
- Biome は JSX/TSX を完全に扱える。Vue と Svelte のファイルは扱いが部分的で、全ルール error の方針と合わない。
- 利用者の多いライブラリほど、AI が書くコードの質が安定し、調べたときの情報も多い。
- Vite は TSX の変換に TypeScript の compiler API を使わず、静的なファイルを出力する。D-52 の埋め込みと合う。
- 画面の状態は [画面ごとの仕様](../architecture/screens.md) の状態の一覧で決まっており、React の部品と状態で素直に表せる。

## 状態

採用

## 検討した案

- **Vue と Vite** — モックの書き方（条件分岐・繰り返し・差し込み）に最も近く、移植は楽になる。ただしテンプレートの型検査に `vue-tsc` が要り、TypeScript 7 の方針とぶつかる。
- **Svelte** — 出力が小さい。`svelte-check` が同じ理由でぶつかり、Biome での扱いも部分的。
- **Preact** — React とほぼ同じ書き方で出力が小さい。ただし一部のライブラリとの互換に注意が要る。埋め込む画面は大きさが問題にならないため、互換の手間を取らない。
- **フレームワークを使わない** — 依存は最小になる。ただし約 30 画面の状態管理を自前で書くことになり、12 週に収まりにくい。
- **Next.js などのサーバー描画** — D-52 の、Go のバイナリに静的なファイルを埋め込む配り方と合わない。
