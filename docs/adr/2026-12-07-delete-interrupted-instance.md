---
status: superseded
---

# 作成が中断した VM の削除受付

この決定は [初回起動待ちを含む削除受付](2026-12-08-delete-interrupted-first-boot.md) に置き換えられた。

## 背景

作成が止まった VM は [VM のライフサイクルの決定](2026-11-20-instance-lifecycle-and-keys.md) に従い、`creating` と作成 Operation への参照を保持する。借り手は API 契約に従ってこの VM の削除を依頼できる。

## 決定

- 有効な貸出の VM で、作成 Operation が `failed` または `waiting_for_input` の場合、削除を受け付ける。`pending`・`running` の作成と競合する場合は 409 を返す。
- 削除の受付と同じトランザクションで元の作成を `canceled` にし、VM を `deleting` にして新しい削除 Operation に紐付ける。止まった理由と受付済みの応答は保持する。作成の再試行と削除受付は同じ状態を確認し、同時に成立させない。

## 理由

[Operation の決定](2026-11-20-operation-contract.md)では `canceled` は再試行の対象外である。削除受付と作成の打ち切りを一緒に保存することで、削除を受け付けた VM の作成が再開されるのを防げる。

削除の実行手順と予約の解放条件は [Issue #29](https://github.com/Pepper-Steak/PeppeSteak/issues/29) で扱う。
