# PeppeSteak

自身の計算資源を、他人へ容易かつセキュアに貸し出すためのプロダクト。
学生5人・約3か月のチーム開発カリキュラムとして作成し、初期の貸出先は信頼できる少人数を想定する。
開発はCodex Pro、Claude MAX等を用いたコーディングを前提とする。

初期はProxmox VE上のVMを貸し出す。貸し出す側が利用者・割当・回収を管理し、借りる側が自分のVMを作成・起動・停止できる構成を目指す。
WebサービスのDNS・HTTPS公開は、借りた資源を利用するための機能として提供する。
Aは既存DDNS、AAAAは各VMからPowerDNSへの更新を利用する。公開Web名はIPv4・IPv6ともCaddyへ到達させる。
借り手のSSH認証鍵は、原則としてEd25519に限定する。
提供系の踏み台は管理ホスト上の専用VMとして配置し、借り手は踏み台を経由して自分の貸出VMへ接続する。

利用料金のユーモア要素は「メンバーに昼飯1回おごり」。

現在は設計と開発基盤の準備段階。Go / TypeScript の設定と DDD の配置方針があり、アプリケーションと実環境の構築は未実装。

## 設計資料

| 資料 | 内容 |
| --- | --- |
| [構想・初期スコープ](docs/PRD.md) | 誰に何を提供するか、初期機能、完成条件 |
| [アーキテクチャ全体](docs/architecture/architecture.md) | 前提、役割分担、構成図、操作の流れ、未決事項 |
| [インフラ構成](docs/architecture/infrastructure.md) | 配置、ネットワーク、DNS、HTTPS、保存・復旧 |
| [ネットワーク構成](docs/architecture/network.md) | IX・Catalyst・NICの役割、VLANと通信制御の案 |
| [バックエンド方針](docs/architecture/backend.md) | API、非同期処理、管理データ、外部API連携 |
| [フロントエンド方針](docs/architecture/frontend.md) | 管理画面、操作と状態の表示 |
| [チーム開発の進め方](docs/development-plan.md) | 担当領域、段階的な実装、統合・検証の方針 |
| [DDD と依存関係](docs/architecture/ddd.md) | コンテキスト、集約、層の依存方向、非同期処理 |
| [開発ツール](docs/tooling.md) | 設定の役割、固定バージョン、lint・型検査・ビルド |
| [セットアップ](docs/setup.md) | ローカル開発環境の準備と最初の確認 |

全体像はアーキテクチャ全体から読む。各資料の「構成案」「提案」は、採用が確定した仕様と区別する。

## 開発の入口

Node.js 26、pnpm 12.9.1、Go 1.27、golangci-lint 2.14.0、GNU Make を用意する。TypeScript は7系を使用する。

```sh
pnpm install --frozen-lockfile
pnpm run check
```

ルートは共通設定と全体コマンド、frontend / e2e は実行環境固有の設定、backend は Go の設定を担当する。
pnpm の lockfile はルートに集約する。Biome は nursery を含む全ルールを error、Go は全リンターを有効にする。
コード全体で DDD を使い、依存方向を自動検査する。詳細は [DDD 方針](docs/architecture/ddd.md)と [開発ツール](docs/tooling.md)を参照する。

起動入口は配置を示す雛形であり、サーバーや UI はまだ起動しない。E2E の spec も未実装。

## 資料の扱い

2026-10-05の会話と[共有会話](https://chatgpt.com/share/6ac32e5e-dc98-83ee-9e17-e14717502566)を起点に整理している。
`hoge.md` は共有会話の選定メモ。最新の整理は `docs/` を参照する。
`self hosted IaaS.md` は約6か月前の構想であり、現行設計の根拠には含めない。
