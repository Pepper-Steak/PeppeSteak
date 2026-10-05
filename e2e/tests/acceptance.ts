/**
 * PRD の受入条件を *.spec.ts に落とすための配置のたたき台。
 * 借り手 A/B の認可、容量予約の競合、VM 操作、公開と解除、
 * 外部 API の失敗からの再開、貸出終了、復旧を利用者の操作で検証する。
 * アプリケーション未実装のため、このファイルにはテストを定義しない。
 */
export const acceptanceScenarios = [
  "borrower-isolation",
  "concurrent-capacity-reservation",
  "instance-lifecycle",
  "endpoint-publication-and-revocation",
  "operation-recovery",
  "lending-revocation",
  "management-restart-recovery",
] as const;
