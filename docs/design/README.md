# 画面の見本（モックとデザインシステム）

デザイン担当が claude.ai で作った「PeppeSteak 管理画面モック」と「PeppeSteak デザインシステム」の写し。

- 写しの版: モックは版 1795163018。デザインシステムは、`system/tokens.json`・`system/tokens.css`・`system/README.md` が版 1795402225、部品の見本（`system/components/`）が版 1795140703。
- モックの正本は claude.ai 側。写しを直接直さず、正本を直してから写し直す（「更新のしかた」）。
- **値（色・文字・余白）の正本はリポジトリの `frontend/src/presentation/ui/tokens/tokens.json`**、部品の実装は `frontend/src/presentation/ui/`。デザインシステムと `system/` の写しは見本として使い、値はここから写さない。モックの中の入力欄の枠線と、注意・停止の丸の色は、トークンより薄い。
- 仕様とモックが食い違うときは、仕様（`screens.md`・`ui-guidelines.md`）を優先し、食い違いを Issue で知らせる。

## モックのファイルの読み方

`mock/*.dc.html` はデザインツール専用の書き方で、ブラウザでそのまま開いても正しく表示されない。`<script type="text/x-dc">` の `data-props` がその画面の**状態の設定**で、`screens.md` の `設定名: 値` と同じ名前にしてある。状態ごとに何が変わるかは `renderVals()` で分かる。

## 写してはいけないもの

- **インラインの `style` の値。** モックは値を直接書いている。`system/components/bundle.css` のクラス名（`ps-btn` など）は実装のクラス名と同じではない。
- **モックの中だけの動き。** 検索・並べ替え・招待リンクの取り消しなど、見た目だけの部品がある。一覧は [`mock/MockGuide.dc.html`](mock/MockGuide.dc.html) の「見た目だけの部品」。
- **API が無い機能。** `screens.md` で「API なし」と書いたものは、契約ができるまで画面に出さない。
- **未決の値。** `ui-guidelines.md` の「まだ決まっていないこと」と `screens.md` の「未決」にある値は仮。定数にまとめ、Issue の番号を添える。

## 更新のしかた

1. claude.ai でモックかデザインシステムを直す。
2. 値を変えたときは、先に `tokens.json` を直して `pnpm run generate:tokens` を実行し、部品を直す。
3. このフォルダーを写し直す。`mock/` には `project/` 以下の `.dc.html` と `canvas.json`（カラー案を除く）を、`system/` にはデザインシステムの `project/` 以下（`design-system.json` を除く）を置く。
4. この README の写しの版を更新する。
5. 仕様が変わったなら、`screens.md` と `ui-guidelines.md` も同じ PR で直す。
