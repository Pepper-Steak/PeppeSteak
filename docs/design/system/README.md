PeppeSteak の管理画面（借り手・貸し手）を作るためのルール集。色・文字・余白はすべて `tokens.json` の名前で指定し、部品は `components/bundle.css` のクラスで組む。

**2026-11-23 から、値の正本はリポジトリの `frontend/src/presentation/ui/tokens/tokens.json`、部品の実装は `frontend/src/presentation/ui/`（React）。** このデザインシステムは見本と考え方の置き場で、値を変えるときはリポジトリを先に直し、ここを合わせる。画面の組み立て方と各画面の状態は、リポジトリの `docs/architecture/ui-guidelines.md` と `docs/architecture/screens.md` に書く。

## 言葉づかい

- 文は「です・ます」で、短く言い切る。感嘆符と絵文字は使わない。
- 操作の起点は「機能名」ではなく「やりたいこと」。メニューと見出しは目的の言葉にし、技術名は小さく添える（「Web で公開（公開サービス）」「接続の鍵（SSH 公開鍵）」）。技術名を消さないことで、使ううちに仕組みも分かるようにする。
- ボタンは「目的語＋動詞」（変更を保存、借り手を登録、ディスクを削除、貸出を終了）。表の行の中では対象が行で分かるので動詞だけ（削除、再登録）。同じ操作には同じ言葉を使う（再試行。「もう一度試す」とは書かない）。
- 用語は使い分けを固定する。作成 = VM、登録 = 鍵・公開名・借り手、追加 = ホスト・テンプレート。
- 日時は `2026-10-19 13:52（10 分前）`。年から書き、相対時間を添える。時刻だけ（`14:02 更新`）は更新時刻に限る。
- エラーは「何が起きたか」と「次にやること」を必ずセットで書く。「満杯」「不正」のような強い言葉は使わない。
- 説明は、取り返しのつかない場面に絞る。ふだんの操作は説明なしで分かるようにし、疑問が出たときのためにⓘ（InfoTip）を残す。

## 色

- 地は `surface-page`（寒色寄りのグレー）、カードは `surface-card`。カードに枠線も影も付けず、地との差で区切る。暖色グレーと太い黒縁は使わない。
- 文字は `ink`、補足は `ink-muted`。これより薄い灰色（`status-off` など）を文字に使わない。
- `accent` は主ボタンの地だけ。1画面に1つ。白抜き文字は `on-accent`。
- 状態は4色の丸と文字（StatusPill）。正常 `status-ok`、注意 `status-warn`、異常 `status-error`、停止 `status-off`。進行中は中抜きの丸。色だけで意味を伝えない。
- 取り消せない操作は `status-error` の文字リンク。確認の中の確定ボタンも塗らず、`surface-card` の地に `status-error` の文字と枠にする。主ボタンの `accent` と色が近いので、形で区別する。
- エラーの帯は `tint-error`、注意の帯は `tint-warn`、案内は `surface-card` か `surface-page`。
- 左のメニューは `nav-bg`。今いる項目は `nav-active`、文字は `nav-text`、補足は `nav-meta`。
- 文字は地に対して 4.5:1、入力欄の枠線と状態の丸は 3:1 以上。2026-11-23 に、入力欄の枠線（`border-input` 3.4:1）、注意の丸（`status-warn`、`fill` の上 4.1:1）、停止の丸（`status-off`、`fill` の上 3.7:1）を濃くして満たした。「PeppeSteak 管理画面モック」の中の色は、濃くする前の値のまま。

## 文字

- 書体は IBM Plex Sans JP（`--font-sans`、Google Fonts で配信）。コマンドと設定例は IBM Plex Mono（`--font-mono`）。
- 大きさは5段階だけ。`page-title` 31px（h1、1画面に1つ）、`figure` 26px（大きな数字だけ）、`section-title` 19px（h2）、`body` 17px（本文）、`small` 15px（補足・日時・列見出し）。15px より小さくしない。
- 見出しには `text-wrap: balance`、本文の行の高さは 1.7。

## 余白と配置

- 画面は「左のメニュー（`nav-width` 232px）＋ 本文（最大 `main-max-width` 1240px）」。本文の上端は `space-32`、左右は 16〜48px。
- 本文はセクションの縦の並び。セクションどうしは `space-24`、見出しとカードは `space-12`、カードの内側は `space-20`。
- 720px 以下ではメニューを上の横一列にし、表は CardTable のカード表示に切り替える。横にスクロールさせない。
- 押せるものは `control-height`（44px）以上。切り替えのチップだけ `control-height-compact`（40px）。

## 角丸・影・動き

- 角丸は `radius-card`（カード・帯）、`radius-control`（ボタン・入力）、`radius-pill`（状態表示・チップ）、`radius-tag`（文中のコード）。
- 影はツールチップの `shadow-tooltip` だけ。
- 動きは付けない。進行中は丸と文字で示す。

## 状態と操作

- 確認の重さは3段階（ConfirmPanel）。元に戻せる操作はすぐ実行して「元に戻す」（10 秒）、元に戻せない操作は確認、影響が大きい操作は名前の入力。
- お知らせは3種類（Notice）。成功は黒い帯と「元に戻す」、エラーは原因と次の一手、案内は白。
- エラーは欄から離れたときに出す。ボタンは原則押せるままにし、押したら問題の欄へ移動して理由を出す。
- 一覧は「通常・0件・読み込み中・失敗」の4状態を必ず作る（EmptyState、Notice）。
- キーボードで選んだ項目には `focus-ring` の 3px の枠（2px 離す）。メニューの上では `on-ink`。

## アイコン

- 線のアイコン。太さ 1.8、大きさ `icon-size` 18px（文中・ボタン内は `icon-size-small` 16px）、色は `currentColor`。
- アイコンセットは Lucide（2026-11-23 に決定）。意味の対応はリポジトリの `docs/architecture/ui-guidelines.md` の「アイコン」（ホーム `House`、VM `Server`、接続の鍵 `KeyRound`、Web で公開 `Globe`、履歴 `History`、ⓘ `Info` など）。モックのアイコンはその場で描いた線画のまま。
- 状態をアイコンで表さない（警告の三角は使わない）。意味のあるアイコンには文字を添える。

## 部品

Button、StatusPill、Card、PageHeader、NavRail、Notice、ConfirmPanel、InfoTip、Field、ChoiceCard、Switch、UsageBar、Stepper、CardTable、EmptyState。各部品の README に、使う場面と、使う側が用意するものを書いた。

## 使い方

- 管理画面は React と Vite で作る（2026-11-20 の ADR）。実装の部品はリポジトリの `frontend/src/presentation/ui/` にあり、開発サーバーの `/console/_ui` で全部品の状態を見られる。ここの `components/bundle.css` は部品の見本で、クラス名は実装と同じではない。
- 値を直接書かない。色・大きさ・余白は `var(--token)` で参照する。
- 画面の見本は「PeppeSteak 管理画面モック」のデザイン。各画面のとりうる状態は、その中の「モックの見方」ページにある。
