# 不採用になった選定メモ（DNS と証明書）

この用途なら、第一候補は **PowerDNS Authoritative + Caddy** にします。

| 役割          | 推奨                       | 理由                                                                                                                                                                               |
| ------------- | -------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 権威DNS       | **PowerDNS Authoritative** | REST APIでZone/RRsetをCRUD可能。DNSSEC対応。SQLite/PostgreSQL等を選べる [PowerDNS Documentation](https://doc.powerdns.com/authoritative/http-api/zone.html?utm_source=chatgpt.com) |
| Reverse Proxy | **Caddy**                  | REST Admin APIで設定変更可能、reloadは無停止かつ失敗時rollback。HTTPS/証明書更新も自動 [Caddy Web Server](https://caddyserver.com/docs/api?utm_source=chatgpt.com)                 |
| DB            | **SQLite3**から開始        | 単一ノードなら十分。PowerDNS APIもRead-Write対応 [PowerDNS Documentation](https://doc.powerdns.com/authoritative/backends/generic-sqlite3.html?utm_source=chatgpt.com)             |
| 将来HA化      | PostgreSQL                 | PowerDNSの公式gpgsql backendがRead-Write API/DNSSEC対応 [PowerDNS Documentation](https://doc.powerdns.com/authoritative/backends/generic-postgresql.html?utm_source=chatgpt.com)   |

想定構成はこんな感じです。

```text
Route53
tukushityann.net.       A/AAAA  <自宅DDNS>
iaas.tukushityann.net.  NS      tukushityann.net.

Internet
   |
   +-- UDP/TCP 53
   |      ↓
   |   PowerDNS Authoritative
   |      zone: iaas.tukushityann.net
   |
   +-- TCP 80/443
          ↓
        Caddy
          ↓
   ┌──────┼────────┐
   VM1    VM2      LXC
```

例えばIaaS側の自動化プログラムがVMを払い出したとき、

```text
VM作成
 ↓
10.10.20.123 割当
 ↓
PowerDNS API
  app01.iaas.tukushityann.net A 10.10.20.123
 ↓
Caddy Admin API
  app01.iaas.tukushityann.net
       → http://10.10.20.123:8080
 ↓
CaddyがTLS証明書取得
```

という一連の処理にできます。PowerDNSは`PATCH /api/v1/servers/localhost/zones/...`でRRsetを直接操作できます。 [PowerDNS Documentation](https://doc.powerdns.com/authoritative/http-api/zone.html?utm_source=chatgpt.com)

Caddyも単なる設定ファイル型ではなく、`localhost:2019`のAdmin APIが本体の設定インターフェースです。設定更新はzero-downtimeで、無効な設定なら既存設定へrollbackされます。 [Caddy Web Server](https://caddyserver.com/docs/api?utm_source=chatgpt.com)

## Traefikとの比較

Docker/Kubernetes主体なら **PowerDNS + Traefik** もかなり良いです。TraefikはDocker labelやKubernetes、Consul、etcdなどを監視して自動的にrouteを生成する設計です。 [Traefik Labs Docs](https://doc.traefik.io/traefik/v3.5/reference/install-configuration/providers/overview/?utm_source=chatgpt.com)

ただし今回のような「自作IaaS APIから明示的にDNSとReverse Proxyを操作する」構成なら、

```text
PowerDNS REST API
Caddy REST API
```

とAPIを直接叩ける **Caddyのほうが綺麗** です。

HAProxyもData Plane APIで完全にAPI管理できますが、別プロセスのData Plane APIが必要で、TLS証明書自動化まで含めるとCaddyより構成が重くなります。 [HAProxy Technologies](https://www.haproxy.com/documentation/haproxy-data-plane-api/?utm_source=chatgpt.com)

なので自宅IaaSなら、

```text
PowerDNS Authoritative
 └─ gsqlite3

Caddy
 └─ Admin API

IaaS Controller
 ├─ PowerDNS API client
 ├─ Caddy API client
 └─ Proxmox API client
```

を推します。

なお `iaas.tukushityann.net NS tukushityann.net` 自体は成立します。`tukushityann.net` のA/AAAAがDDNSで常に自宅を指し、UDP/TCP 53をPowerDNSへ到達させれば動きます。管理上は将来的に `ns1.tukushityann.net` を専用にしたほうが分かりやすいですが、必須ではありません。
