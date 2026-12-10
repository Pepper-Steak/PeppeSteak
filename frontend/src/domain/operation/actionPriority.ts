const rankedReasons = [
  ["worker_stopped", "history"],
  ["compute_host_unreachable", "hosts"],
  ["operation_retry_limit_reached", "history"],
  ["publication_certificate_unavailable", "borrowers"],
  ["state_drift_unrecoverable", "hosts"],
  ["datacenter_firewall_disabled", "hosts"],
  ["operation_waiting_for_input", "history"],
  ["storage_usage_high", "none"],
  ["secret_expiring", "none"],
  ["organization_application_pending", "organizations"],
  ["github_org_sync_failed", "organizations"],
  ["github_org_link_lost", "organizations"],
  ["organization_without_admin", "organizations"],
] as const;

type ActionReason = (typeof rankedReasons)[number][0];
type ActionArea = (typeof rankedReasons)[number][1];

interface ActionNotice {
  readonly id: string;
  readonly reason: ActionReason;
  readonly summary: string;
  readonly details?: string | undefined;
  readonly target: string;
  readonly detectedAt: string;
}

interface RankedAction extends ActionNotice {
  readonly area: ActionArea;
  readonly isAbnormal: boolean;
}

const abnormal = 5;
const actionPriority = (reason: ActionReason): number =>
  rankedReasons.findIndex(([candidate]) => candidate === reason);

// 画面仕様上の暫定ルール。同種は新しい検出を先に出す。
const rankActions = (items: readonly ActionNotice[]): readonly RankedAction[] =>
  items
    .toSorted((a, b) => {
      const byPriority = actionPriority(a.reason) - actionPriority(b.reason);
      if (byPriority !== 0) {
        return byPriority;
      }
      return Date.parse(b.detectedAt) - Date.parse(a.detectedAt);
    })
    .map((item) => {
      const priority = actionPriority(item.reason);
      // 受け取った通知（取得のキャッシュの値）は書き換えず、新しい値を返す。
      return {
        area: rankedReasons[priority]?.[1] ?? "none",
        details: item.details,
        detectedAt: item.detectedAt,
        id: item.id,
        isAbnormal: priority >= 0 && priority <= abnormal,
        reason: item.reason,
        summary: item.summary,
        target: item.target,
      };
    });

export { type ActionNotice, type RankedAction, rankActions };
