import type { OperationKind } from "../../../application/operation/history.ts";
import type { Operation, OperationStatus } from "../../../application/operation/operation.ts";
import type { SelectOption } from "../../ui/Field/Select.tsx";
import type { StatusTone } from "../../ui/StatusPill/StatusPill.tsx";

interface StatusLabel {
  readonly label: string;
  readonly tone: StatusTone;
}

const statusLabels = new Map<OperationStatus, StatusLabel>([
  ["canceled", { label: "打ち切り", tone: "off" }],
  ["failed", { label: "失敗", tone: "error" }],
  ["pending", { label: "受付済み", tone: "running" }],
  ["running", { label: "処理中", tone: "running" }],
  ["succeeded", { label: "完了", tone: "ok" }],
  ["waiting_for_input", { label: "対応待ち", tone: "warn" }],
]);

const kindLabels = new Map<OperationKind, string>([
  ["create_endpoint", "公開を登録"],
  ["create_instance", "VM を作成"],
  ["delete_endpoint", "公開を解除"],
  ["delete_instance", "VM を削除"],
  ["pause_lending", "貸出を一時停止"],
  ["resume_lending", "貸出を再開"],
  ["start_instance", "VM を起動"],
  ["stop_instance", "VM を停止"],
  ["terminate_lending", "貸出を終了"],
]);

type StepStatus = Operation["steps"][number]["status"];

/** 段階の状態の表示名。まだ着手していない段階を、Operation 全体の「受付済み」と区別する。 */
const stepStatusLabels = new Map<StepStatus, string>([
  ["failed", "失敗"],
  ["pending", "未着手"],
  ["running", "処理中"],
  ["succeeded", "完了"],
]);

const all = { label: "すべて", value: "" };

export const statusOptions: readonly SelectOption[] = [
  all,
  ...Array.from(statusLabels, ([value, { label }]) => ({ label, value })),
];
export const kindOptions: readonly SelectOption[] = [
  all,
  ...Array.from(kindLabels, ([value, label]) => ({ label, value })),
];

export const operationKind = (value: string): OperationKind | undefined =>
  Array.from(kindLabels.keys()).find((key) => key === value);
export const operationStatus = (value: string): OperationStatus | undefined =>
  Array.from(statusLabels.keys()).find((key) => key === value);

export const statusLabel = (status: OperationStatus): StatusLabel =>
  statusLabels.get(status) ?? { label: "不明", tone: "off" };

export const stepStatusLabel = (status: StepStatus): string =>
  stepStatusLabels.get(status) ?? "不明";

export const kindLabel = (value: string): string => {
  const kind = operationKind(value);
  if (kind !== undefined) {
    return kindLabels.get(kind) ?? value;
  }
  return value;
};
