# 総括のための全体ガイド（インフラ以外）

更新日: 2026-11-07 / 対象: インフラ以外（Backend・Frontend・Worker・E2E・進行管理）を総括する人

この資料は既存の資料を読む順番と要点をまとめた**案内**であり、正本ではない。
事実・決定・未決の状態は [decisions.md](decisions.md) だけが正本で、ここでは `D-xx`・`Q-xx` の ID で参照する。食い違ったら正本を優先し、この資料を直す。

---

## 1. 読む順番

| 順   | 資料                                                                                        | 読む目的                                               |
| ---- | ------------------------------------------------------------------------------------------- | ------------------------------------------------------ |
| 1    | [PRD](PRD.md)                                                                               | 何を作り、何ができたら完成か（Acceptance Criteria）    |
| 2    | [アーキテクチャ](architecture/architecture.md)                                              | 構成、主なリソース、処理の流れ                         |
| 3    | [DDD と依存関係](architecture/ddd.md)                                                       | コンテキスト、集約、不変条件、層の依存方向             |
| 4    | [管理 UI 向け API](architecture/api.md) と `api/openapi.yaml`                               | Frontend と Backend の契約、エラーと status の規約     |
| 5    | [バックエンド](architecture/backend.md)                                                     | Worker、認証・セッション、外部製品との連携、管理データ |
| 6    | [フロントエンド](architecture/frontend.md)                                                  | 画面一覧と状態の表示                                   |
| 7    | [`backend/AGENTS.md`](../backend/AGENTS.md)                                                 | 操作を1つ足す手順（AI にもこれを読ませる）             |
| 8    | [開発ツール](tooling.md)・[セットアップ](setup.md)                                          | lint 方針とコマンド                                    |
| 9    | [チーム開発の進め方](development-plan.md)                                                   | 担当と工程の案                                         |
| 参考 | [インフラ構成](architecture/infrastructure.md)・[ネットワーク構成](architecture/network.md) | インフラ担当との境界を理解するときだけ                 |

`hoge.md` と `self hosted IaaS.md` は過去のメモなので、要件の根拠にしない。

---

## 2. 製品を一言でいうと

貸し手（運営者1人）が、信頼できる少人数の借り手に、自分の Proxmox 機器の上の**専用 VM** を、**上限と期限付き**で貸す管理システム。
期限が来たら、操作・SSH・Web 公開を確実に止める。

```mermaid
flowchart LR
    A[1. 貸出開始<br/>貸し手が招待・上限・期限] --> B[2. 利用準備<br/>借り手がログイン・SSH 鍵登録]
    B --> C[3. VM 作成<br/>テンプレートとサイズを選ぶ]
    C --> D[4. VM 利用<br/>踏み台経由 SSH・起動停止・削除]
    D --> E[5. Web 公開<br/>名前.iaas.tukushityann.net を HTTPS で]
    E --> F[6. 貸出終了<br/>期限到来 or 貸し手の操作]
    D --> F
    F -.->|ディスク削除は別操作 Q-10| G[残る資源の確認]
```

完成の判定は [PRD の Acceptance Criteria](PRD.md#acceptance-criteria)。**E2E か実機で確認していない項目は完成扱いにしない。**

---

## 3. 全体構成とインフラとの境界

アプリ側は「管理 VM の中の Go のバイナリ1つ」（D-52）。UI・API・Worker・照会専用入口・ホスト鍵の受付口が同じプロセスで動く。
それ以外の機器・ネットワーク・Caddy の基本設定・踏み台の sshd はインフラ担当の範囲。

```mermaid
flowchart TB
    subgraph App["アプリ担当の範囲（総括の対象）"]
        direction TB
        UI[管理 UI<br/>TypeScript]
        API[Backend API<br/>Go / oapi-codegen]
        Worker[Worker<br/>process manager]
        Lookup[照会専用入口<br/>踏み台向け・別 listener]
        HostKey[ホスト鍵の受付口<br/>VM の phone_home 向け・別 listener]
        DB[(管理 DB<br/>SQLite + Ent)]
        UI -->|REST + JSON| API
        API --> DB
        Worker <--> DB
        Lookup --> DB
        HostKey --> DB
    end

    subgraph Infra["インフラ担当の範囲"]
        direction TB
        Caddy[Caddy<br/>TLS 終端・転送]
        Bastion[踏み台 VM<br/>sshd AuthorizedKeysCommand]
        PVE[提供ホスト3台<br/>Proxmox VE]
        Net[IX3315 / VLAN / Firewall の基盤]
        Tmpl[VM テンプレート<br/>cloud-init phone_home]
    end

    subgraph Ext["外部サービス"]
        IdP[OIDC IdP<br/>Q-01]
        R53[Route 53]
    end

    Caddy --> UI
    Caddy --> API
    Worker -->|Admin API loopback 全体を POST /load| Caddy
    Worker -->|API token| PVE
    Worker -->|CNAME 作成・削除| R53
    API -->|OIDC| IdP
    Bastion -->|fingerprint を照会| Lookup
    Tmpl -.->|初回起動時| HostKey
```

### インフラ担当と決めておく接点

アプリの実装がインフラ側の値・仕様に依存する箇所。早めに「誰がいつ決めるか」を合わせる。

| 接点                    | アプリ側が必要とするもの                                                           | 関連                                                           |
| ----------------------- | ---------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| 照会専用入口            | 踏み台からの呼び出し方式・認証（mTLS など）・応答形式・上限時間                    | Q-05、[network.md の照会型の接続許可](architecture/network.md) |
| ホスト鍵の受付口        | テンプレートの `phone_home` が送る内容と送信元 IP                                  | D-16、Q-21                                                     |
| Proxmox API             | token の権限、pool 名、ホストごとの CA、VMID の範囲、Firewall で生成する規則の中身 | D-60〜D-63                                                     |
| VM テンプレートとサイズ | テンプレート ID、サイズ定義（CPU・メモリ・ディスク・`rate`・I/O 上限）             | Q-07、D-66                                                     |
| Caddy                   | Admin API の場所、管理 UI・既存サービスの経路を含む設定の雛形                      | D-25、D-51                                                     |
| Route 53                | IAM の権限範囲、ゾーン ID、TTL                                                     | D-19、Q-17                                                     |
| 検証環境                | 入れ子の Proxmox、`stg.iaas.tukushityann.net:8443`、更新の手順                     | D-70〜D-72                                                     |
| 秘密情報の渡し方        | systemd credentials のファイル名                                                   | D-54                                                           |
| 起動時の処理            | `Type=notify` で `READY=1` を送る、SIGTERM で段階を保存して終える                  | D-48、D-52                                                     |

---

## 4. ドメインモデル

### 4.1 コンテキストと集約

4つの境界づけられたコンテキスト（D-01）。コンテキストをまたぐときは application の公開契約かイベントを使い、他の domain を直接触らない。

```mermaid
flowchart LR
    subgraph identity
        User[User<br/>外部 ID・SSH 公開鍵]
        Invitation[Invitation]
    end
    subgraph lending
        Lending[Lending<br/>期限・状態]
        Ledger[AllocationLedger<br/>上限・容量・予約・IP<br/>システムに1つ]
    end
    subgraph compute
        Host[Host<br/>提供ホスト]
        Instance[Instance<br/>VM]
    end
    subgraph publication
        PublicName[PublicName<br/>名前が ID]
        Endpoint[Endpoint<br/>名前と VM のポート]
    end

    Lending -.UserID.-> User
    Ledger -.LendingID / HostID.-> Lending
    Instance -.ReservationID.-> Ledger
    Instance -.HostID.-> Host
    Endpoint -.InstanceID.-> Instance
    Endpoint -.名前.-> PublicName
    PublicName -.LendingID.-> Lending

    PM[[application/processmanager<br/>Operation]] --> Instance
    PM --> Endpoint
    PM --> Lending
```

点線は ID による参照（他の集約を丸ごと持たない）。Operation は業務の状態ではなく、application が永続化する処理の記録。

### 4.2 不変条件の早見

正本は [ddd.md の集約と不変条件](architecture/ddd.md#集約と不変条件)。レビューで一番見るべきところ。

| 集約             | 一言でいうと                                                                                                    |
| ---------------- | --------------------------------------------------------------------------------------------------------------- |
| Lending          | 有効でない貸出では、作成・起動・公開を受け付けない。一時停止と再開は貸し手だけ                                  |
| AllocationLedger | 予約中も含めて、借り手の上限とホストの容量を超えない。IP は重複させない。予備・冷却のルールを守る（D-15、D-46） |
| Host             | 保守中と、Firewall が有効と確かめられていないホストには配置しない                                               |
| Instance         | 決めた状態遷移だけを許す。ホスト鍵は1回だけ記録できる                                                           |
| PublicName       | 予約名は使わない。使用中・保留・冷却中の名前を他の貸出へ渡さない                                                |
| Endpoint         | 自分の Instance と、自分の貸出が持つ公開名だけを使う                                                            |
| User             | 鍵は Ed25519 だけ。fingerprint と外部 ID は全利用者の間で一意                                                   |
| Invitation       | 1回だけ使え、72時間で失効する                                                                                   |

### 4.3 状態遷移

**貸出（Lending）**（D-10、D-68）

```mermaid
stateDiagram-v2
    [*] --> 有効
    有効 --> 一時停止: 貸し手が一時停止
    一時停止 --> 有効: 貸し手が再開
    有効 --> 終了処理中: 期限到来 / 貸し手が終了
    一時停止 --> 終了処理中: 期限到来 / 貸し手が終了
    終了処理中 --> 終了: すべての段階を確認
    終了 --> [*]
```

一時停止中も期限は止まらない。終了処理中・一時停止になった時点で、借り手の新しい操作と踏み台の新規認証を拒否する。

**IP アドレス**（割当台帳の中、D-15・D-46）

```mermaid
stateDiagram-v2
    [*] --> 空き
    空き --> 予約: VM 作成の予約
    予約 --> 使用中: VM 作成
    使用中 --> 予備: 貸出中に VM 削除を確認
    予備 --> 予約: 同じ貸出の新しい VM（優先）
    予備 --> 冷却中: 貸出終了
    使用中 --> 冷却中: 貸出終了後に VM 削除を確認
    冷却中 --> 空き: 冷却期間の経過（Q-06）
```

VM が Proxmox 上にある間は、停止中でも貸出終了後でも「使用中」のまま。

**公開名（PublicName）**（D-22）

```mermaid
stateDiagram-v2
    [*] --> 使用中: 公開を登録
    使用中 --> 保留: 公開を解除（元の借り手が保持）
    保留 --> 使用中: 同じ貸出で再登録
    使用中 --> 冷却中: 貸出終了
    保留 --> 冷却中: 貸出終了
    冷却中 --> [*]: 冷却期間の経過（Q-19）
```

保留中の名前も、公開名の数の上限に数える。

---

## 5. 処理の流れ（非同期と Operation）

外部製品を変える操作は、API が **202 と Operation の ID** を返し、Worker が非同期に進める。画面は `GET /operations/{id}` を polling する。

### 5.1 VM 作成

```mermaid
sequenceDiagram
    actor B as 借り手
    participant UI as 管理 UI
    participant API as Backend API
    participant DB as 管理 DB
    participant W as Worker
    participant PVE as Proxmox
    participant VM as 借り手の VM

    B->>UI: テンプレートとサイズを選ぶ
    UI->>API: POST /instances（Idempotency-Key 付き）
    API->>API: 認可、貸出が有効か、入力の検証
    API->>DB: 1つの Tx で 割当台帳の予約 + Instance + Operation を保存
    API-->>UI: 202 + Operation
    loop polling
        UI->>API: GET /operations/{id}
    end
    W->>DB: 未完了の Operation を取得
    W->>PVE: full clone（tags に Operation ID）
    W->>PVE: cloud-init（鍵・IP）、Firewall、onboot=1、起動
    W->>DB: 段階ごとの結果を保存
    VM->>API: phone_home でホスト鍵（ホスト鍵の受付口）
    API->>DB: Instance にホスト鍵を1回だけ記録
```

### 5.2 Web 公開

```mermaid
sequenceDiagram
    participant API as Backend API
    participant W as Worker
    participant PVE as Proxmox Firewall
    participant R53 as Route 53
    participant C as Caddy

    API->>API: 公開名の形式・予約名・重複、VM とポートを検証
    API-->>W: PublicName + Endpoint + Operation を保存
    W->>PVE: Caddy から VM のポートへの通信を許可
    W->>R53: CNAME を作成し INSYNC を待つ
    W->>C: 有効な全 Endpoint を含む設定を POST /load
    W->>C: 証明書の取得を確認
    W-->>API: 利用可能（available）
```

DNS を先、Caddy を後にする（Caddy が反映直後に ACME の検証を始めるため）。解除は逆の順で、公開名は保留にする。

### 5.3 貸出の終了

```mermaid
flowchart LR
    S[終了処理中にする<br/>新しい操作・SSH 認証を拒否] --> P[Caddy から外す<br/>CNAME を削除]
    P --> F[踏み台から VM を遮断<br/>onboot=0 → 停止]
    F --> R[公開名・削除済み VM の IP を冷却中に]
    R --> E[全段階を確認して終了]
```

### 5.4 失敗と再試行の原則

- Proxmox・Caddy・Route 53 をまたぐトランザクションは持たない。段階ごとに結果を保存し、未完了の段階だけ再実行する。
- タイムアウトしたら、外部の状態を確かめてから再試行する（VM は tags の Operation ID、CNAME は名前と値で確認）。
- **再試行の直前に貸出の状態を確認する。** 終了した貸出の処理は、接続や公開を復活させずに打ち切る。
- 外部 API は DB トランザクションの外で呼ぶ。
- 直らない失敗は貸し手の「要対応」に出す。通知は送らない（D-50）。

---

## 6. コードの構成と依存方向

```mermaid
flowchart TB
    root[cmd/PeppeSteak<br/>composition root・wire.go] --> pres
    root --> infra
    pres[presentation/&lt;context&gt;<br/>HTTP ↔ DTO の変換だけ] --> app
    app[application/&lt;context&gt;<br/>ユースケース・認可・Tx 境界・port] --> dom
    infra[infrastructure/&lt;context&gt;<br/>Ent・外部 API・鍵解析・時計] --> app
    infra --> dom
    dom[domain/&lt;context&gt;<br/>集約・不変条件・標準ライブラリだけ]
```

| 書きたいこと                                                | 置く場所         |
| ----------------------------------------------------------- | ---------------- |
| 「この値は不正」「この状態からは遷移できない」              | domain           |
| 「この人はこの対象を操作してよいか」「Tx の範囲」「再試行」 | application      |
| SQL、外部 API、鍵の解析、乱数、時計                         | infrastructure   |
| JSON と DTO の変換、HTTP status                             | presentation     |
| 依存の組み立て、フラグ、秘密情報の読み込み                  | `cmd/PeppeSteak` |

Frontend（`frontend/src/{domain,application,infrastructure,presentation}`）と E2E も同じ考え方。依存方向は depguard（Go）と dependency-cruiser（TS）で機械的に検査される。

### 操作を1つ足す手順（全員共通）

正本は [`backend/AGENTS.md`](../backend/AGENTS.md)。見本は identity の SSH 公開鍵。

```mermaid
flowchart LR
    A[1. 契約<br/>api/openapi.yaml] --> B[生成<br/>make -C backend generate<br/>pnpm run generate:api]
    B --> C[2. domain<br/>不変条件 + 表形式テスト]
    C --> D[3. application<br/>ユースケース + fake で認可テスト]
    D --> E[4. infrastructure<br/>Ent + 実 SQLite テスト<br/>migration を追加]
    E --> F[5. presentation<br/>変換だけ]
    F --> G[6. wire.go<br/>api_test.go で 401/403/404/409/422]
    G --> H[pnpm run check]
```

### API の規約で必ず守ること

| 規約       | 内容                                                                              |
| ---------- | --------------------------------------------------------------------------------- |
| 他人の資源 | 403 ではなく **404**（存在を漏らさない）                                          |
| 呼び出し元 | cookie のセッションから決める。本文や URL の利用者 ID を信用しない                |
| CSRF       | GET 以外は `Origin` 完全一致と `Sec-Fetch-Site: same-origin` を middleware で検査 |
| 非同期     | 外部製品を変える操作は 202 + Operation、`Idempotency-Key` 必須                    |
| エラー     | RFC 9457 problem+json。Frontend は `code` で表示を決める                          |
| 状態       | `desiredState` と `observedState`・`observedAt` を分ける                          |

---

## 7. 担当と工程

### 7.1 担当（development-plan.md の案）

```mermaid
flowchart LR
    Lead((総括<br/>インフラ以外))
    T1[1: Frontend<br/>画面・接続案内・進捗表示]
    T2[2: 貸出と認可<br/>OIDC・認可・上限期限・鍵・終了]
    T3[3: VM と Worker<br/>Proxmox 連携・割当台帳・process manager]
    T4[4: 接続と公開<br/>踏み台・照会入口・Caddy・Route 53]
    T5[5: 統合と運用<br/>CI・E2E・バックアップ]
    Infra[インフラ担当<br/>VLAN・IX・Proxmox・Firewall の基盤]

    Lead --- T1
    Lead --- T2
    Lead --- T3
    Lead --- T4
    Lead --- T5
    T4 <-->|照会入口・Caddy 設定・Firewall 規則| Infra
    T3 <-->|Proxmox API・テンプレート| Infra
    T5 <-->|検証環境・実機の受入| Infra
```

担当4と5はインフラとの重なりが大きい。アプリのコード（照会入口の実装、Caddy 設定の生成、Route 53 の adapter）は総括の範囲、機器と基盤の設定はインフラ担当、と線を引いておく。

### 7.2 工程（12週の案）

```mermaid
timeline
    title 工程の案（週）
    1〜2週 : 決める・試す : Q-01〜Q-05・Q-08・Q-17 / API と状態モデルの合意 / 踏み台と Firewall を実機で小さく試す
    3〜5週 : 1台で貸出を通す : 登録→ログイン→鍵→VM 作成→SSH→起動停止→手動の終了
    6〜7週 : Web 公開 : CNAME と Caddy で公開・解除 / 外からの HTTPS / 公開名の保留
    8〜9週 : 複数ホストと期限 : 3台への配置 / 同時の作成依頼 / 期限による終了 / IP の予備と冷却
    10週 : 運用 : 途中失敗からの再開 / 再起動後の復元 / バックアップと退避のリハーサル
    11〜12週 : 受入と引継ぎ : PRD の完成条件の確認 / デモ / 手順と既知の制約
```

各段階で利用の流れを1本ずつ端から端まで通す。最後にまとめて接続しない。

### 7.3 縦切りの依存関係

インフラ以外で、どの順で作ると後工程が止まらないか。

```mermaid
flowchart TD
    ID[identity<br/>SSH 鍵・ログイン] --> OIDC[OIDC ログインと招待<br/>Q-01]
    ID --> LEND[lending: Lending と割当台帳<br/>adminCreateLending・getMyLending]
    LEND --> OP[Operation と process manager の土台<br/>getOperation・retry]
    OP --> FAKE[Proxmox・Caddy・Route 53 の fake adapter<br/>Q-16]
    FAKE --> INST[compute: VM 作成・起動・停止・削除]
    INST --> LOOK[照会専用入口<br/>Q-05]
    INST --> HK[ホスト鍵の受付口<br/>Q-21]
    INST --> PUB[publication: 公開・解除]
    LEND --> TERM[貸出の終了・一時停止]
    INST --> TERM
    PUB --> TERM
    FE[Frontend の土台<br/>Q-08] --> SCREENS[各画面]
    ID --> FE
    TERM --> E2E[E2E とデモシナリオ]
    SCREENS --> E2E
```

割当台帳（AllocationLedger）と Operation の土台は、VM・公開・終了のすべてが乗るので最初に固める。

---

## 8. レビューの観点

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

---

## 9. よく使うコマンド

```sh
pnpm install --frozen-lockfile
pnpm run check                 # 生成物の差分・lint・型・Go のテスト（PR 前に必須）
pnpm run format
make -C backend generate       # 契約か Ent の schema を変えたとき
pnpm run generate:api          # 契約を変えたとき（TS の型）
make -C backend check          # Go 側だけ
go run ./cmd/PeppeSteak -dev-auth -allowed-origin http://127.0.0.1:8080   # backend/ で開発用に起動
```

---

## 10. 総括として最初にやること

1. 作業ツリーにある未コミットの変更の持ち主を確認する。
2. `decisions.md` の Q-01・Q-08・Q-16 の決め方と期限を関係者と決め、記録する。
3. インフラ担当と、3 の接点の表について「誰がいつ値を出すか」を合意する。
4. 割当台帳と Operation の土台を誰が作るか決める（7.3 の依存の根元）。
5. 最終デモ（[development-plan.md の最終デモ](development-plan.md#最終デモ)）から逆算して、E2E のシナリオ一覧を先に作る。
