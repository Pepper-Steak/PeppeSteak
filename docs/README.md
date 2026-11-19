# 資料の追加・更新方法

このページは運用案内です。要件・事実・決定・Issue の正本は、それぞれ以下の場所に置きます。

| 内容                         | 正本                           | 追加・更新方法                       |
| ---------------------------- | ------------------------------ | ------------------------------------ |
| 目的・完成条件               | [PRD](PRD.md)                  | プロダクトの範囲や完成条件を更新     |
| 設計                         | [architecture/](architecture/) | 実現方法やコンテキスト間の契約を更新 |
| 事実                         | [facts/](facts/)               | 対象ごとのファイルに記録             |
| 決定                         | [adr/](adr/)                   | 1決定につき1つの ADR を追加          |
| 未決事項・調査・作業・不具合 | GitHub Issues                  | 内容に合う Issue Form から登録       |
| 一覧                         | [decisions.md](decisions.md)   | 生成物。直接編集しない               |
| AI 向け参照カタログ          | [catalog.json](catalog.json)   | 生成物。参照先だけを持つ             |

## 事実を追加する

1. 機器・サービス・プロジェクトなどの対象に合わせて `docs/facts/` のファイルを選びます。対象がなければ対象別ファイルを追加し、先頭に `# <対象名>` を置きます。
2. 新しい事実は、連番を割り当てず、内容が分かる `##` 見出しで記録します。移行済みの `F-xx` 見出しは既存参照のため維持します。
3. 確認方法・根拠と、まだ確認できていない点を本文に分けて書きます。未確認の問いや追加調査は GitHub Issue にします。
4. `pnpm run docs:index` で索引を生成し、`pnpm run docs:index:check` で最新か確認します。

索引は対象ファイルの `#` 見出しを対象名に、各 `##` 見出しを記録名に使います。新しい事実の見出しも索引に載ります。

```md
# IX3315

## GE0 の接続状態

確認方法と分かったこと。未確認の点は未確認と書く。
```

## 決定を記録する

- 新しい決定は `docs/adr/YYYY-MM-DD-<slug>.md` に1件ずつ追加します。`D-xx` の次の番号は割り当てません。既存の D-ID は参照を保つため変更しません。
- ADR には「背景」「決定」「理由」「状態」を記載し、先頭の YAML front matter に `status: adopted` を置きます。採用した決定の状態は `採用` とします。
- 決定を変更するときは新しい ADR を追加し、古い ADR の front matter を `status: superseded`、本文の状態を `置換済み` にして、新しい ADR へリンクします。
- 実装と同時に決めた設計は、その実装PRで ADR とコードを一緒に更新できます。独立した資料変更は小さなPRにまとめます。

```yaml
status: adopted
```

YAML front matter の後にタイトルと「背景」「決定」「理由」「状態」の見出しを置きます。

## GitHub Issue を使う

`.github/ISSUE_TEMPLATE/` のフォームを内容に合わせて選びます。ラベルはフォームが付けます。

| フォーム                                                         | 用途                           |
| ---------------------------------------------------------------- | ------------------------------ |
| [question.yml](../.github/ISSUE_TEMPLATE/question.yml)           | 仕様・運用の未決事項           |
| [investigation.yml](../.github/ISSUE_TEMPLATE/investigation.yml) | 実機・機器・外部サービスの調査 |
| [task.yml](../.github/ISSUE_TEMPLATE/task.yml)                   | 実装・文書化・運用準備         |
| [bug.yml](../.github/ISSUE_TEMPLATE/bug.yml)                     | 不具合                         |

新しい Issue に Q-xx の連番は割り当てず、文書や API からは Issue 番号（`#123`）で参照します。移行前の Q-ID は、既存Issueのタイトルと索引で対応を確認できます。`docs/open-questions.json` はその移行対応表で、新しいIssueの登録簿ではありません。

既存 Q-ID の一括移行には `scripts/docs/migrate-open-questions.mjs` を使います。引数なしでは dry-run で、`--apply` を付けると不足分の Issue を作成して対応表を更新します。これは既存Qの移行用で、新しい Issue の登録には使いません。

Issue の結論が出たら、調査結果は対象別の事実ファイルへ、採用した判断は ADR へ反映し、Issue を閉じます。PRで作業を完了する場合は `Closes #123` で関連付けます。

## 生成索引を更新する

`docs/decisions.md` と `docs/catalog.json` は事実ファイル、ADR、移行済み Q-ID 対応表から生成します。直接編集せず、元資料を変更した後に次を実行します。

```sh
pnpm run docs:index
pnpm run docs:index:check
```

CI の `Docs index` も両方の生成物が最新か確認します。未決Issueの本文・議論・状態は GitHub を正本とし、索引には移行前 Q-ID と Issue 番号の対応を残します。

## AI が資料を探す

1. まずリポジトリルートの `AGENTS.md` を読み、資料の正本と参照ルールを確認します。
2. `docs/catalog.json` で対象名・見出し・既存の F-ID / D-ID から関連資料を探し、`path` のファイルを正本として読みます。カタログには本文や決定状態を複製していません。
3. 未決事項・調査・作業・不具合の内容や現在の状態は、カタログの旧 Q-ID 対応だけでは判断せず、GitHub Issue を `gh issue view <番号>` などで確認します。
4. `docs/decisions.md` は人間向けの一覧です。最新かどうかは `pnpm run docs:index:check` で確認できます。
