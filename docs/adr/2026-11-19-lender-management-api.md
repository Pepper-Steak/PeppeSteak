---

## status: adopted

# 貸し手の管理 API の範囲

## 背景

管理 UI のモックには、`api/openapi.yaml` に対応する操作がない機能があった。貸出の期限・上限の変更、延長の依頼と結果の通知、提供ホストの容量の表示・変更、テンプレートとサイズの管理、貸し手向けの処理履歴、残ったディスクの削除、VM の中で動くポートの自動検出の7つ。設計資料（[フロントエンド](../architecture/frontend.md)、[インフラ構成](../architecture/infrastructure.md)）と ADR に照らして、初期版で API を足すものと足さないものを分ける。

## 決定

次を API に加える。

- **貸出の期限・上限の変更**: `PATCH /admin/lendings/{lendingId}`。有効か一時停止中の貸出だけを対象とし、期限は未来の時刻、上限は現在の使用量と予約以上に限る。DB と割当台帳（D-18）だけを変えるので同期で行う。
- **提供ホストの容量と保守中**: `GET /admin/compute-hosts` と `PATCH /admin/compute-hosts/{computeHostId}`。貸出容量（D-89）は割当済みと予約の合計を下回れない。保守中（D-49）もここで切り替える。ホストの登録（接続先と API token）は構築時に行い、この API では作らない。
- **テンプレートの登録と有効・無効**: `GET`・`POST /admin/templates` と `PATCH /admin/templates/{templateId}`。ホストごとのテンプレートの VMID を組で登録する。VM が参照するので削除はしない。
- **貸し手向けの処理履歴と再試行**: `GET /admin/operations`、`GET /admin/operations/{operationId}`、`POST /admin/operations/{operationId}/retry`。Operation に `lendingId` と `requestedBy` を加える。
- **残ったディスクの削除**: `GET /admin/lendings/{lendingId}/instances` と `DELETE /admin/instances/{instanceId}`。終了した貸出の VM だけを対象とする。

次は初期版で API に加えない。

- **延長の依頼と結果の通知**: 借り手は製品の外で貸し手に連絡し、貸し手が期限を変える。借り手は新しい期限を `/me/lending` で確かめる。
- **サイズの管理**: サイズは #22 で決める固定の定義とし、画面から変えない。
- **ポートの自動検出**: 公開するポートは借り手が入力する。

## 理由

- 借り手ごとに同時に有効な貸出は1つで（D-10）、終了すると VM・公開・接続をすべて回収する。期限・上限を変える操作がないと、延長も組織の承認後の上限の見直しもできない。
- 割当台帳に容量を入れる経路がないと、VM を配置できない。容量と保守中の状態は管理 DB に置き、貸し手が画面で扱うと設計している（[インフラ構成](../architecture/infrastructure.md)）。秘密情報の API token は管理 DB に置かないので（[秘密情報](../architecture/infrastructure.md)）、ホストの登録自体は API にしない。
- OS の更新でテンプレートを入れ替える必要がある。VM は full clone で作るので（D-65）、古いテンプレートを無効にしても既存の VM は影響を受けない。サイズは NIC の `rate` とディスクの上限を含み（D-66）、変えると割当台帳と既存の VM との整合が崩れやすい。
- 他の借り手の Operation は返さないので、`/operations` では貸し手が借り手の失敗した処理を見られない。要対応の `operation_retry_limit_reached` から再試行でき、期限到来で Worker が作った終了も履歴に出す必要がある。PRD の運用要件は処理履歴と再試行。
- ディスクは削除まで容量を使用中として数え、VM が残る間は IP も使用中のまま（D-46）。終了した借り手は操作できないので、貸し手が消せないと容量と IP が戻らない。保持期間と Worker による自動の削除は #26 で決める。
- 製品は push の通知をしない（D-50）。借り手は信頼できる少人数で、依頼を製品に入れると集約と状態遷移が1つ増える。
- Backend から VM の中を見る経路はない。QEMU guest agent を使うと Worker に権限を足すことになり、結果は借り手が書き換えられる信用できない値になる。Caddy から VM のポートを探ると、登録したポートだけを通す Firewall の方針（[ネットワーク構成](../architecture/network.md)）と衝突する。

## 状態

採用

## 検討した案

- **延長を、終了して新しい貸出を作ることで代える** — 終了で VM・公開・接続を回収するので、借り手の環境が失われる。
- **借り手の延長の依頼と、要対応への表示** — D-50 で借り手への通知の手段がなく、少人数の貸出では製品の外の連絡で足りる。
- **提供ホストの容量を構築用の管理コマンドで登録する** — 設計は画面で登録するとしており、domain を通らない書き込みの経路が増える。
- **既存の `/operations` を貸し手には全件返す** — 権限ごとに `/admin` へ分け、検査を1か所にまとめる規約（[管理 UI 向け API](../architecture/api.md)）に合わない。
