import type { Operation } from "../../application/operation/operation.ts";

const operationTitles: ReadonlyMap<Operation["kind"], string> = new Map([
  ["create_endpoint", "Web 公開の登録"],
  ["create_instance", "VM の作成"],
  ["delete_endpoint", "Web 公開の解除"],
  ["delete_instance", "VM の削除"],
  ["pause_lending", "貸出の一時停止"],
  ["resume_lending", "貸出の再開"],
  ["start_instance", "VM の起動"],
  ["stop_instance", "VM の停止"],
  ["terminate_lending", "貸出の終了"],
]);

const operationStatusLabels: ReadonlyMap<Operation["status"], string> = new Map([
  ["canceled", "中止"],
  ["failed", "失敗"],
  ["pending", "待機中"],
  ["running", "進行中"],
  ["succeeded", "完了"],
  ["waiting_for_input", "入力待ち"],
]);

const operationStatusTones: ReadonlyMap<
  Operation["status"],
  "ok" | "running" | "warn" | "error" | "off"
> = new Map([
  ["canceled", "off"],
  ["failed", "error"],
  ["pending", "running"],
  ["running", "running"],
  ["succeeded", "ok"],
  ["waiting_for_input", "warn"],
]);

export const operationTitle = (kind: Operation["kind"]): string => {
  const title = operationTitles.get(kind);
  if (title === undefined) {
    return "操作";
  }
  return title;
};

export const operationStatusLabel = (status: Operation["status"]): string => {
  const label = operationStatusLabels.get(status);
  if (label === undefined) {
    return "不明";
  }
  return label;
};

export const operationStatusTone = (
  status: Operation["status"],
): "ok" | "running" | "warn" | "error" | "off" => {
  const tone = operationStatusTones.get(status);
  if (tone === undefined) {
    return "off";
  }
  return tone;
};
