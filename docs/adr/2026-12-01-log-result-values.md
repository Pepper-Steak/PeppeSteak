---

## status: adopted

# ログと監査の result は4つの値に固定し、レベルは result から決める

## 背景

アプリのログと監査の記録は `result` を持つが、値の決め方が場所ごとに違っていた。アクセスログは 4xx をすべて `rejected` とし、401・403 と入力の誤りを分けられなかった。管理操作の監査は失敗をすべて `error` とし、SSH 公開鍵の削除で対象が見つからない場合は `denied` としていた。監査の行は結果にかかわらず INFO で出ていた。状態の知らせには `warning` を付けていた（Issue #137、PR #127 の議論）。
値が文字列の直書きだったため、新しい値や綴りの違いを型で防げなかった。

## 決定

`result` は操作の結果、ログのレベルは重さとして分け、レベルは `result` から決める。値は次の4つ。

| 値 | 意味 | 場面 | レベル |
| --- | --- | --- | --- |
| `success` | 完了した、または受け付けた | 2xx・3xx、監査の成功、起動・停止 | INFO |
| `rejected` | 要求の内容や対象の状態が原因で断った | 400・404・405・409・410・422 | WARN |
| `denied` | 認証・認可・CSRF の検査で断った | 401・403 | WARN |
| `error` | サーバー側の想定外の失敗 | 5xx、起動・停止の失敗 | ERROR |

- アクセスログと監査の行も含め、レベルは `result` から決める。
- 202 で受け付けた操作は `success`。その後の結果は Operation に残す（D-73）。
- `warning` はやめる。状態の知らせ（画面のビルドがない、要求 ID の生成の失敗など）には `result` を付けず、レベルで探す。起動そのものは `application.started` の `success` で記録する。
- 監査の記録の `Result` も同じ値にする。DB の列は文字列のままで、保存のときに infrastructure で文字列にする。
- 値は `application/outcome` の `Result` 型にする。中身を隠した struct で、文字列から作れない。ゼロ値は `error` として扱い、設定忘れを目立たせる。`apperror.Kind` からは `outcome.FromKind`、HTTP の status からは `httpapi` の `resultFromStatus` で決め、すべての Kind で両者が一致することをテストで確かめる。
- `result` キーの直書きは golangci-lint の sloglint（`forbidden-keys`）で禁止する。書くのは `outcome.Result.Attr` だけ。

## 理由

- OWASP の Logging Cheat Sheet は、結果と重さを別の項目として扱う。分けると、検索は `result`、警報は `level` でできる。
- 401・403 は攻撃や権限の問題の手がかり、400 系は入力の誤りで、見る人と急ぎ方が違う。
- 型にすると、値の追加と綴りの違いをコンパイルで防げる。Kind と status の対応は表のテストで保てる。
- `reason` を使う監査では、`result` が粗い分類、`reason` が詳しい理由と役割が分かれる。

| 推奨 | 採否 |
| --- | --- |
| Result status（Success・Fail・Defer） | 調整。Fail を `rejected`・`denied`・`error` に分ける。Defer は採らない（202 は `success`、その後は Operation） |
| Reason | 採用。監査の `reason` をそのまま使う |
| Severity を別の項目に | 採用。slog のレベル |
| 分類を資料にして一貫させる（Note B） | 採用 |
| Logging Vocabulary の INFO・WARN・CRITICAL | 調整。slog に CRITICAL がないので `denied` は WARN、`error` は ERROR |

## 状態

採用

## 検討した案

- **`warning` を残す** — 状態の知らせは操作の結果ではなく、起動自体は `application.started` の `success` で記録される。値が増えるだけなので採らない。
- **401・403 も `rejected` にまとめる** — 攻撃や権限の問題と入力の誤りを分けられない。
- **文字列型の `Result` にする** — 任意の値を渡せてしまい、綴りの違いを防げない。
