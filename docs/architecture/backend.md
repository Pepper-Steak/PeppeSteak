# バックエンド方針案

更新日: 2026-10-05 / 状態: 設計たたき台

Backendは、利用者が希望するVM・公開サービスの状態を保存し、Proxmox・PowerDNS・Caddyへ反映する。
初期はAPIとWorkerを一つのアプリケーション内で動かす構成案とする。
全体の責任分担は[アーキテクチャ全体](architecture.md)を参照する。

## 実装構造

既存の `backend/src/` の区分を利用する案。`go.mod` は空で、言語・ライブラリはまだ確定していない。

| 区分 | 責任 |
| --- | --- |
| presentation | HTTP API、入力の受け取り、認証情報の取得、応答 |
| application | VM操作とWeb公開の手順、認可、Operationの進行 |
| domain | Instance・Endpoint・IP割当・上限・状態のルール |
| infrastructure | DB、Proxmox/PowerDNS/Caddyクライアント、時刻・ログ |

外部APIの具体的な型と認証情報をdomainへ持ち込まず、applicationから連携用インターフェースを呼ぶ。
Goを採用する場合は、この構造をpackageに落とす。

## APIの責任

- ログインした利用者と管理者の権限を確認する。
- VM・Endpointの所有者、サイズ・台数の上限、名前の重複を検証する。
- 公開対象を管理下のVMと許可ポートに限定する。
- 作成・起動・停止・公開の依頼をOperationとして永続化する。
- 一覧・詳細では、希望する状態と観測した状態・取得時刻を返す。

長い処理は受付後にOperation IDを返す案とする。画面はそのIDで進捗を取得する。
同じ依頼の再送を識別し、外部製品への二重作成を避ける。
認証方式と具体的なAPIパスは、利用者管理と画面設計を決めてから定義する。

## 管理データ

| データ | 主な内容 |
| --- | --- |
| User | 利用者ID、認証との対応、管理者権限、リソース上限 |
| Instance | 所有者、node/VMID、テンプレート・サイズ、希望・観測状態 |
| IPAllocation | 内部IP、割当先、予約・使用・解放待ちの区別 |
| Endpoint | 所有者、FQDN、Instance、port/protocol、DNS・経路・TLS状態 |
| Operation | 種類、対象、段階、外部タスクID、試行回数、失敗理由 |

管理DBはSQLiteで始める候補。PowerDNSのSQLiteとは独立させる。
DNSやCaddyの設定はこのデータから生成するが、製品固有のSOAやTLS設定は各製品の設定として保持する。

## Workerと再照合

1. 永続化された未処理Operationを取得する。
2. 対象の現在の状態と、前回の実行結果を確認する。
3. 未完了の段階だけを実行し、外部タスクの結果を保存する。
4. 一時的な失敗は間隔を空けて再試行し、入力不備は修正待ちとして表示する。
5. 起動時・定期的な再照合で、希望する状態との差を確認する。

初期は単一Workerで外部への変更を直列に処理する案。Operationはメモリ内だけに置かない。
外部APIのタイムアウトでは、作成が完了している可能性を調べてから再実行する。
初回の再照合で未登録の既存VMを削除するような動作は行わず、明示的に管理下に登録したリソースを対象とする。

## 外部製品との連携

| 連携先 | 方針 |
| --- | --- |
| Proxmox | 専用のAPI token、必要な権限、TLS検証。外部タスクの完了も確認 |
| PowerDNS | HTTP APIで管理対象RRsetを更新。専用DBを直接変更しない |
| Caddy | JSON設定を生成してAdmin APIへ反映。共通設定と全Endpointを含め、変更を直列化 |

Proxmox tokenはユーザーとtokenの権限に基づくため、必要権限を実際の操作に合わせて設定する。
[Proxmox API token文書](https://github.com/proxmox/pve-docs/blob/master/pveum.adoc#api-tokens)。

PowerDNSのRRset更新・削除はZones APIを使う。
[PowerDNS Zones API](https://doc.powerdns.com/authoritative/http-api/zone.html)。

Caddyの `POST /load` は設定を置き換えるため、他の公開サービスや管理画面の設定を含めた生成を行う。
設定更新が成功しても、アプリの到達性とTLSの準備完了は別に確認する。
[Caddy API](https://caddyserver.com/docs/api)。

公開解除・VM回収で途中失敗した場合は、残った経路・DNS・VM・IP予約をOperationに記録する。
削除済みという表示を、外部製品での削除確認より先に確定させない。
