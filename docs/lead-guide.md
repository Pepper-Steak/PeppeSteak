# 総括のための全体ガイド（インフラ以外）

対象: インフラ以外（Backend・Frontend・Worker・E2E・進行管理）を総括する人

この資料は既存の資料を読む順番と要点をまとめた**案内**であり、正本ではない。
事実は [対象別の事実](decisions.md)、決定は ADR、未決事項は GitHub Issues が正本。この案内では既存の `D-xx` と Issue 番号で参照し、食い違ったら正本に合わせる。

---

## 1. 読む順番

| 順 | 資料 | 読む目的 |
| --- | --- | --- |
| 1 | [PRD](PRD.md) | 何を作り、何ができたら完成か（Acceptance Criteria） |
| 2 | [アーキテクチャ](architecture/architecture.md) | 構成、主なリソース、処理の流れ |
| 3 | [管理 UI 向け API](architecture/api.md) と `api/openapi.yaml` | Frontend と Backend の契約、エラーと status の規約 |
| 4 | [バックエンド](architecture/backend.md) | Worker、認証・セッション、外部製品との連携、管理データ |
| 5 | [フロントエンド](architecture/frontend.md) | 画面一覧と状態の表示 |
| 6 | [`backend/AGENTS.md`](../backend/AGENTS.md) | 操作を1つ足す手順（AI にもこれを読ませる） |
| 7 | [開発ツール](tooling.md)・[セットアップ](setup.md) | lint 方針とコマンド |
| 8 | [チーム開発の進め方](development-plan.md) | 担当と工程の案 |
| 参考 | [インフラ構成](architecture/infrastructure.md)・[ネットワーク構成](architecture/network.md) | インフラ担当との境界を理解するときだけ |

---

## 2. インフラとの境界

アプリのコード（照会入口の実装、Caddy 設定の生成、Route 53 の adapter）は総括の範囲、機器・ネットワーク・Caddy の基本設定・踏み台の sshd はインフラ担当の範囲とする。[担当](development-plan.md#担当)の4と5はインフラとの重なりが大きい。

アプリの実装がインフラ側の値・仕様に依存する箇所。早めに「誰がいつ決めるか」を合わせる。

| 接点 | アプリ側が必要とするもの | 関連 |
| --- | --- | --- |
| 照会専用入口 | 呼び出し方法、送信元確認、応答、処理時間の上限 | D-83、[network.md の照会型の接続許可](architecture/network.md) |
| ホスト鍵の受付口 | テンプレートの `phone_home` が送る内容と送信元 IP | D-16、#32 |
| Proxmox API | token の権限、pool 名、ホストごとの CA、VMID の範囲、Firewall で生成する規則の中身 | D-60〜D-63 |
| VM テンプレートとサイズ | テンプレート ID、サイズ定義（CPU・メモリ・ディスク・`rate`・I/O 上限） | #22、D-66 |
| Caddy | Admin API の場所、管理 UI・既存サービスの経路を含む設定の雛形 | D-25、D-51 |
| Route 53 | IAM 主体と権限（D-56）、ゾーン ID は接続設定時に確認、TTL（D-84） | D-19 |
| 検証環境 | 入れ子の Proxmox、`stg.iaas.tukushityann.net:8443`、更新の手順 | D-70〜D-72 |
| 秘密情報の渡し方 | systemd credentials のファイル名 | D-54 |
| 起動時の処理 | `Type=notify` で `READY=1` を送る、SIGTERM で段階を保存して終える | D-48、D-52 |

---

## 3. 不変条件の早見

レビューで一番見るべきところ。

| 集約 | 一言でいうと |
| --- | --- |
| Lending | 有効でない貸出では、作成・起動・公開を受け付けない。一時停止と再開は貸し手だけ |
| AllocationLedger | 予約中も含めて、借り手の上限とホストの容量を超えない。IP は重複させない。予備・冷却のルールを守る（D-15、D-46） |
| Host | 保守中と、Firewall が有効と確かめられていないホストには配置しない |
| Instance | 決めた状態遷移だけを許す。ホスト鍵は1回だけ記録できる |
| PublicName | 予約名は使わない。使用中・保留・冷却中の名前を他の貸出へ渡さない |
| Endpoint | 自分の Instance と、自分の貸出が持つ公開名だけを使う |
| User | 鍵は Ed25519 だけ。fingerprint と外部 ID は全利用者の間で一意 |
| Invitation | 1回だけ使え、72時間で失効する |

---

## 4. 縦切りの依存関係

インフラ以外で、どの順で作ると後工程が止まらないか。

```mermaid
flowchart TD
    ID[identity<br/>SSH 鍵・ログイン] --> OIDC[OIDC ログインと招待<br/>D-77]
    ID --> LEND[lending: Lending と割当台帳<br/>adminCreateLending・getMyLending]
    LEND --> OP[Operation と process manager の土台<br/>getOperation・retry]
    OP --> FAKE[Proxmox・Caddy・Route 53 の fake adapter<br/>#25]
    FAKE --> INST[compute: VM 作成・起動・停止・削除]
    INST --> LOOK[照会専用入口<br/>D-83]
    INST --> HK[ホスト鍵の受付口<br/>#32]
    INST --> PUB[publication: 公開・解除]
    LEND --> TERM[貸出の終了・一時停止]
    INST --> TERM
    PUB --> TERM
    FE[Frontend の土台<br/>#23] --> SCREENS[各画面]
    ID --> FE
    TERM --> E2E[E2E とデモシナリオ]
    SCREENS --> E2E
```

割当台帳（AllocationLedger）と Operation の土台は、VM・公開・終了のすべてが乗るので最初に固める。

---

## 5. レビューの観点

AI で書いたコードも含めて、PR では次を必ず確認する（[development-plan.md](development-plan.md#ai-を使う開発とレビュー)）。

- [ ] 認可の漏れ: 他人の ID を直接指定して 404 になるか。一覧に他人の資源が混ざらないか
- [ ] 業務ルールが domain にあるか。handler や DTO の検証だけで決めていないか
- [ ] 割当台帳の予約の競合: 版番号の検査、競合時に読み直して再検証しているか
- [ ] 途中失敗: 段階の結果を保存しているか。外部 API を Tx の中で呼んでいないか
- [ ] 終了後の再試行で、接続・公開が復活しないか
- [ ] `Idempotency-Key` で二重に作成しないか
- [ ] 否定側のテスト: 401・403・404・409・422、壊れた鍵、他の種別の鍵、秘密鍵
- [ ] lint の抑制を足していないか（足すなら理由付き、D-14）
- [ ] 生成物を手で直していないか、適用済みの migration を書き換えていないか
- [ ] 秘密情報・セッションの検証子・トークンをログに出していないか（D-73）

