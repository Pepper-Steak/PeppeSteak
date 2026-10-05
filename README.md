# PeppeSteak

Proxmox VE上のVM操作と、WebサービスのDNS・HTTPS公開をまとめて管理する、自宅向けIaaSの構想。
利用者は自分と信頼できる少人数を想定する。

現在は設計段階。リポジトリにはディレクトリの雛形があり、アプリケーションと実環境の構築は未実装。

## 設計資料

| 資料 | 内容 |
| --- | --- |
| [構想・初期スコープ](docs/PRD.md) | 誰に何を提供するか、初期機能、完成条件 |
| [アーキテクチャ全体](docs/architecture/architecture.md) | 前提、役割分担、構成図、操作の流れ、未決事項 |
| [インフラ構成](docs/architecture/infrastructure.md) | 配置、ネットワーク、DNS、HTTPS、保存・復旧 |
| [バックエンド方針](docs/architecture/backend.md) | API、非同期処理、管理データ、外部API連携 |
| [フロントエンド方針](docs/architecture/frontend.md) | 管理画面、操作と状態の表示 |

全体像はアーキテクチャ全体から読む。各資料の「構成案」「提案」は、採用が確定した仕様と区別する。

## 資料の扱い

2026-10-05の会話と[共有会話](https://chatgpt.com/share/6ac32e5e-dc98-83ee-9e17-e14717502566)を起点に整理している。
`hoge.md` は共有会話の選定メモ。最新の整理は `docs/` を参照する。
`self hosted IaaS.md` は約6か月前の構想であり、現行設計の根拠には含めない。
