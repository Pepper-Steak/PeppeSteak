# プロジェクト

移行元の事実 ID と内容を保った記録です。確認方法と未確認事項は各項目に記載しています。

## F-01

目的は、自身の計算資源を他人へ容易かつセキュアに貸し出すこと

## F-02

ある程度の開発経験がある学生5人が、約3か月のチーム開発カリキュラムとして作る。Codex Pro・Claude MAX 等を用いたコーディングを前提とする

## F-03

利用者は自分と信頼できる少人数

## F-04

VM の実行基盤は Proxmox VE

## F-12

提供用の踏み台は管理ホスト上の VM とする

## F-13

SSH 認証鍵は原則 Ed25519。初期に受け付ける形式は OpenSSH の `ssh-ed25519`

## F-14

料金案内のユーモア要素は「利用料金：メンバーに昼飯1回おごり」

## VM の変更 API の受付

PR #55 の契約では、作成・起動・停止・削除は Operation を返し、鍵の照会設定の変更だけが同期で VM を返す。作成時の SSH 公開鍵は借り手から決まり、依頼者が選択する項目はない。削除後の公開サービス・ディスク・容量の扱いは [#29](https://github.com/Pepper-Steak/PeppeSteak/issues/29) で管理する。

## VM の一覧・詳細と接続案内

PR #55 の API 契約では、VM の一覧・詳細は `lifecycle`、`desiredState`、`observedState` を別々に返す。接続に必要な情報が準備済みで VM のホスト鍵が未受信の場合、接続案内は `host_key_unknown` と fingerprint の `null` を返す。未受信時の接続可否と鍵の再送方法は [#32](https://github.com/Pepper-Steak/PeppeSteak/issues/32) で管理する。
