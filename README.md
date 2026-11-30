# PeppeSteak

自身の計算資源を、他人へ容易かつセキュアに貸し出すためのプロダクト。
学生5人・約3か月のチーム開発カリキュラムとして作成し、初期の貸出先は信頼できる少人数を想定する。
開発はCodex Pro、Claude MAX等を用いたコーディングを前提とする。

初期は Proxmox VE 上の VM を貸し出す。貸し手が借り手・上限・期限を管理し、借り手は自分の VM を作成・起動・停止できる。
借り手は踏み台を経由して自分の VM へ SSH 接続し、必要なら VM 内の Web サービスを `<名前>.iaas.tukushityann.net` で HTTPS 公開できる。
DNS は Route 53 で完結させ、公開・解除では Worker が公開名の CNAME・Caddy の経路・VM の Firewall を変更する。初期版は IPv4 だけで公開する。

利用料金のユーモア要素は「メンバーに昼飯1回おごり」。

現在は設計と開発基盤の準備段階。Go / TypeScript の設定と DDD の配置方針があり、アプリケーションと実環境の構築は未実装。

## 設計資料

| 資料                                                    | 内容                                                                                                                                                          |
| ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [構想・初期スコープ](docs/PRD.md)                       | 誰に何を提供するか、初期機能、完成条件                                                                                                                        |
| [事実・決定・未決事項の索引](docs/decisions.md)         | 対象別の事実、ADR、GitHub Issues への入口                                                                                                                     |
| [資料の追加・更新方法](docs/README.md)                  | 事実・決定・Issue の追加、索引の更新、PR の進め方                                                                                                             |
| [アーキテクチャ全体](docs/architecture/architecture.md) | 構成、リソース、処理の流れ、公開名と DNS                                                                                                                      |
| [インフラ構成](docs/architecture/infrastructure.md)     | 配置、貸出容量、提供ホストの準備、検証環境、HTTPS、IdP の登録、管理 VM の配置と更新、秘密情報、ログと記録、悪用への対応、保存・復旧、再起動と停電、停止の影響 |
| [ネットワーク構成](docs/architecture/network.md)        | VLAN、通信制御、Proxmox Firewall、踏み台                                                                                                                      |
| [バックエンド](docs/architecture/backend.md)            | API、Worker、照会専用入口、外部製品との連携                                                                                                                   |
| [フロントエンド](docs/architecture/frontend.md)         | 画面、接続案内、状態の表示                                                                                                                                    |
| [UI の決まり](docs/architecture/ui-guidelines.md)       | 配置、ボタンと確認の段階、状態とお知らせ、入力、言葉、日時、一覧、アクセシビリティ                                                                            |
| [画面ごとの仕様](docs/architecture/screens.md)          | 各画面の目的、行き来、とりうる状態、使う API、未決事項                                                                                                        |
| [画面の見本](docs/design/README.md)                     | モックとデザインシステムの写し、読み方、画面とファイルの対応                                                                                                  |
| [チーム開発の進め方](docs/development-plan.md)          | 担当領域、段階的な実装、統合・検証の方針                                                                                                                      |
| [DDD と依存関係](docs/architecture/ddd.md)              | コンテキスト、集約、層の依存方向、非同期処理                                                                                                                  |
| [開発ツール](docs/tooling.md)                           | 設定の役割、固定バージョン、lint・型検査・ビルド                                                                                                              |
| [セットアップ](docs/setup.md)                           | ローカル開発環境の準備と最初の確認                                                                                                                            |

PRD とアーキテクチャ全体から読む。決定は ADR、未決事項はリンク先の GitHub Issue で確認する。

## 開発の入口

Node.js 26、pnpm 12.9.1、Go 1.27、golangci-lint 2.14.0、GNU Make を用意する。TypeScript は7系を使用する。

```sh
pnpm install --frozen-lockfile
pnpm run check
```

ルートは共通設定と全体コマンド、frontend / e2e は実行環境固有の設定、backend は Go の設定を担当する。
pnpm の lockfile はルートに集約する。Biome は nursery を含む全ルールを error、Go は全リンターを有効にし、違反は原則コードを直して解消する。
コード全体で DDD を使い、依存方向を自動検査する。詳細は [DDD 方針](docs/architecture/ddd.md)と [開発ツール](docs/tooling.md)を参照する。

起動入口は配置を示す雛形であり、サーバーや UI はまだ起動しない。E2E の spec も未実装。

## 資料の扱い

[共有会話](https://chatgpt.com/share/6ac32e5e-dc98-83ee-9e17-e14717502566)を起点に整理している。
`hoge.md` は共有会話の選定メモ。PowerDNS の自宅運用は採用しなかった（[D-03](docs/adr/d-03.md)）。
`self hosted IaaS.md` は過去の構想であり、現行設計の根拠には含めない。
