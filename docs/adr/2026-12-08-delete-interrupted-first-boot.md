---
status: adopted
---

# 初回起動待ちを含む作成が中断した VM の削除受付

## 背景

[従来の決定](2026-12-07-delete-interrupted-instance.md)は `creating` 中に止まった作成の削除を扱う。`awaiting_first_boot` でも、ホスト鍵の受け取りを待つ作成 Operation が止まることがある。

## 決定

- 有効な貸出の VM が `creating` または `awaiting_first_boot` で、作成 Operation が `failed` または `waiting_for_input` の場合、削除を受け付ける。`pending`・`running` の作成と競合する場合は 409 を返す。
- 削除の受付と同じトランザクションで元の作成を `canceled` にし、VM を `deleting` にして新しい削除 Operation に紐付ける。止まった理由と受付済みの応答は保持する。作成の再試行と削除受付は同じ状態を確認し、同時に成立させない。

## 理由

初回起動後も止まった作成を打ち切って VM を削除できるようにする。作成の打ち切りと削除受付を一緒に保存することで、削除を受け付けた VM の作成が再開されるのを防ぐ。

ホスト鍵を受け取れなかった場合の接続可否と再送方法は [Issue #32](https://github.com/Pepper-Steak/PeppeSteak/issues/32)、削除の実行手順と予約の解放条件は [Issue #29](https://github.com/Pepper-Steak/PeppeSteak/issues/29) で扱う。
