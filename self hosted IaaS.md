## レベル1：システムコンテキスト図（System Context）

### 登場人物・システム

* **Person: エンドユーザ**  
  * ブラウザからアカウントを作成し、自分用サブドメイン経由でSSH/HTTP(S)を利用  
* **Person: 管理者（あなた）**  
  * ポータルやProxmox、nginxを運用・保守  
* **System: 自宅IaaSプラットフォーム**  
  * ユーザ毎にサブドメインを割り当て、VM/コンテナにプロキシ  
* **External System: DNSホスティング（Route53）**  
  * \*.example.net（実際は \*.tukushityann.net 等）を管理  
* **External System: ACME CA（Let’s Encryptなど）**  
  * DNS-01で証明書を発行  
* **External System: ISP / インターネット**  
  * PPPoE IPv4/v6 デュアルスタックで外部と接続

### 関係ざっくり

* エンドユーザ → 自宅IaaS：https\://portal.example.netでアカウント・サブドメイン操作  
* エンドユーザ → 自宅IaaS：ssh user1.example.net / https\://user1.example.net  
* 自宅IaaS → Route53：DNS-01用TXTレコード・A/AAAAレコードの更新  
* 自宅IaaS → ACME CA：証明書の取得・更新  
* 自宅IaaS → ISP：インターネットへの送受信

#### PlantUML（C4-PlantUML）例：コンテキスト

graph TD

  %% People

  user\[("Person: エンドユーザ\<br\>自分用サブドメイン経由でサービスを利用")\]

  admin\[("Person: 管理者\<br\>インフラを設計・運用")\]

  %% Systems inside home IaaS

  subgraph home\[System: 自宅IaaSプラットフォーム\]

    portal\["System: アカウント & サブドメイン管理ポータル\<br\>(Blazor Server)"\]

    proxy\["System: リバースプロキシ\<br\>(nginx on infra-01)"\]

    tenant\["System: テナントVM/コンテナ群\<br\>(Proxmox上のゲスト)"\]

  end

  %% External systems

  dns\["External System: DNSホスティング\<br\>(Route53)"\]

  ca\["External System: ACME CA\<br\>(Let's Encrypt 等)"\]

  isp\["External System: ISP / インターネット\<br\>(PPPoE IPv4/v6)"\]

  %% Relationships

  user \--\>|アカウント登録・管理\<br\>HTTPS| portal

  user \--\>|ユーザサービス利用\<br\>SSH/HTTP/HTTPS via userXX.example.net| proxy

  admin \--\>|設定・監視\<br\>HTTPS| portal

  admin \--\>|nginx設定/ログ確認\<br\>SSH| proxy

  admin \--\>|VM/コンテナ管理\<br\>Proxmox GUI/SSH| tenant

  portal \--\>|リバースプロキシ設定を反映\<br\>API/設定ファイル| proxy

  proxy \--\>|L4/L7プロキシ\<br\>SSH/HTTP/HTTPS| tenant

  proxy \--\>|A/AAAA/TXTレコード更新\<br\>Route53 API| dns

  proxy \--\>|証明書取得・更新\<br\>ACME DNS-01| ca

  home \--\>|インターネット接続\<br\>PPPoE IPv4/v6| isp

---

## レベル2：コンテナ図（Container）

「自宅IaaSプラットフォーム」システムの中身をコンテナ単位で分解します。

### コンテナ一覧（例）

* **C1: Blazor Server アプリ（Account Portal）**  
  * 機能：アカウント発行、サブドメイン登録、SSH公開鍵登録、利用状況表示  
  * 接続先：構成DB、nginx構成管理、認証基盤  
* **C2: 構成DB（RDB: PostgreSQL/MariaDBなど）**  
  * ユーザ、サブドメイン、テナントVM、公開鍵などを保持  
* **C3: nginx リバースプロキシ（infra-01）**  
  * HTTPS終端（SNI＋\*.example.net）  
  * 80/443/SSH等をユーザ毎バックエンドにプロキシ  
  * Certbot/ACMEクライアントと連携して証明書自動更新  
* **C4: Certbot / ACME クライアント**  
  * Route53 DNS-01を使って \*.example.net の証明書を取得  
* **C5: Proxmox VE**  
  * テナントVM/コンテナを管理  
  * 管理用GUI/APIを提供  
* **C6: テナントVM/コンテナ（Tenant Node）**  
  * 各ユーザ用のSSH/HTTP(S)サービス  
* **C7: 監視・ログ基盤（任意：Prometheus/Grafana/Lokiなど）**  
  * nginx・Proxmox・VMのメトリクス/ログ収集

#### PlantUML（C4-PlantUML）例：コンテナ

graph TD

  %% People

  user\[("Person: エンドユーザ")\]

  admin\[("Person: 管理者")\]

  %% Platform containers

  subgraph home\[System: 自宅IaaSプラットフォーム\]

    portal\["C1: Account Portal\<br\>Blazor Server\<br\>アカウント管理・サブドメイン登録UI"\]

    db\[("C2: Config DB\<br\>PostgreSQL\<br\>ユーザ・サブドメイン・VM情報")\]

    proxy\["C3: Reverse Proxy\<br\>nginx\<br\>HTTPS終端 \+ L4/L7プロキシ"\]

    certbot\["C4: ACME Client\<br\>certbot\<br\>DNS-01で証明書取得・更新"\]

    proxmox\["C5: Proxmox VE\<br\>ハイパーバイザ\<br\>VM/コンテナ管理"\]

    tenant\["C6: Tenant VMs/CTs\<br\>Linux VMs/CTs\<br\>ユーザ毎のサービス(SSH, Web等)"\]

    monitor\["C7: Monitoring/Logging\<br\>Prometheus/Grafana/Loki 等\<br\>メトリクス・ログ収集/可視化"\]

  end

  %% External systems

  dns\["External System: DNSホスティング\<br\>(Route53)"\]

  ca\["External System: ACME CA\<br\>(Let's Encrypt 等)"\]

  %% Relations \- users

  user \--\>|アカウント作成/設定変更\<br\>HTTPS| portal

  user \--\>|ユーザサービス利用\<br\>SSH/HTTP/HTTPS| proxy

  admin \--\>|VM/コンテナ管理\<br\>Web GUI/SSH| proxmox

  admin \--\>|ダッシュボード閲覧\<br\>HTTPS| monitor

  %% Relations \- internal

  portal \--\>|読み書き\<br\>SQL| db

  portal \--\>|vhost/上流設定を反映\<br\>設定テンプレート or API| proxy

  proxy \--\>|プロキシ / フォワード\<br\>SSH/HTTP/HTTPS| tenant

  certbot \--\>|TXTレコード追加/削除\<br\>Route53 API| dns

  certbot \--\>|ACMEプロトコル\<br\>DNS-01チャレンジ| ca

  certbot \--\>|証明書配置/再読み込みトリガ\<br\>cron/hooks| proxy

  proxy \--\>|アクセスログ/メトリクス出力| monitor

  proxmox \--\>|VMリソース・状態を送信| monitor

---

## レベル3：コンポーネント図（Blazor Serverアプリ）

Blazor Server「Account Portal」だけを分解します。

### 主なコンポーネント（例）

* **Component: Web UI (Razor Components)**  
  * アカウント登録画面、サブドメイン一覧、SSH鍵登録画面  
* **Component: Application Services**  
  * AccountService  
  * SubdomainService  
  * TenantProvisioningService  
  * SslBindingService（nginx設定への反映）  
* **Component: Persistence（EF Core Repository）**  
  * UserRepository, TenantRepository, SubdomainRepository  
* **Component: Integration（外部連携）**  
  * NginxConfigClient（テンプレート生成 or API呼び出し）  
  * ProxmoxApiClient（将来：自動でVM作成/削除する場合）  
* **Component: AuthN/AuthZ**  
  * ASP.NET Core Identity or 外部IdP連携

#### PlantUML（C4-PlantUML）例：コンポーネント

graph TD

  %% Container boundary: Account Portal

  subgraph portal\[Container: Account Portal Blazor Server\]

    ui\["Component: Razor UI\<br\>Blazor Components\<br\>アカウント/サブドメイン/SSH鍵の画面"\]

    appSvc\["Component: Application Services\<br\>C\# サービス群\<br\>ビジネスロジック"\]

    repo\["Component: Repositories\<br\>EF Core\<br\>DBへの永続化アクセス"\]

    nginxClient\["Component: NginxConfigClient\<br\>C\# HTTP/SSH Client\<br\>nginx設定の更新"\]

    auth\["Component: AuthN/AuthZ\<br\>ASP.NET Core Identity\<br\>ユーザ認証・権限管理"\]

  end

  db\[("Container: Config DB\<br\>PostgreSQL\<br\>ユーザ・テナント情報")\]

  proxy\["Container: Reverse Proxy\<br\>nginx\<br\>L4/L7プロキシ"\]

  %% Relations inside portal

  ui \--\>|ログイン/ログアウト/認可チェック| auth

  ui \--\>|操作（登録・更新・削除）| appSvc

  appSvc \--\>|ドメインモデルの保存・取得| repo

  appSvc \--\>|vhost/stream設定を反映| nginxClient

  %% Outside relations

  repo \--\>|SQLクエリ| db

  nginxClient \--\>|設定反映・reload\<br\>SSH/API| proxy

```

```

