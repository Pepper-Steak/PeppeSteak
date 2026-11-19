# Route 53

移行元の事実 ID と内容を保った記録です。確認方法と未確認事項は各項目に記載しています。

## F-10

`tukushityann.net` は Route 53 で管理し、ゾーン頂点の A は既存の DDNS 処理が Route 53 へ更新している

## F-17

Route 53 を読み取って確認: `iaas.tukushityann.net` に `tukushityann.net` への NS 委任が残っている。SOA の TTL と minimum はどちらも 86400

## F-35

権威サーバ（`ns-879.awsdns-45.net`）への問い合わせで確認: 既存 DDNS が更新するゾーン頂点の A の TTL は 300
