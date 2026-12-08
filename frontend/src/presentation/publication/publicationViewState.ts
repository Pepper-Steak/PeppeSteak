// biome-ignore-all lint/security/noSecrets: Japanese display copy is not a credential.
import type { ApiFailure } from "../../application/api/ApiResult.ts";
import type { ConsoleLendingStatus } from "../../application/lending/consoleReads.ts";
import type { Operation } from "../../application/operation/operation.ts";
import { inspectProgress } from "../../application/publication/publications.ts";
import { fieldErrorMessages } from "../api/apiErrors.ts";
import type { Step } from "../ui/Stepper/Stepper.tsx";
import type {
  PublicationField,
  PublicationFieldErrors,
  PublicationFields,
  PublicationNotice,
} from "./publicationProps.ts";

const numericPort = /^\d{1,5}$/u;
const maxPort = 65_535;
type RegistrationStage = ReturnType<typeof inspectProgress>[number]["label"];
const stageLabel: Readonly<Record<RegistrationStage, string>> = {
  certificate: "証明書の準備",
  name: "名前の登録",
  route: "経路設定",
};
const stepLabels = new Map<string, string>([
  ["allow_port", "ポートの準備"],
  ["create_dns_record", "名前の登録"],
  ["apply_route", "経路設定"],
  ["await_certificate", "証明書の準備"],
  ["remove_route", "経路の解除"],
  ["delete_dns_record", "名前の解除"],
  ["revoke_port", "ポートの解除"],
]);

const formErrors = (fields: PublicationFields): PublicationFieldErrors => {
  const result: Partial<Record<PublicationField, string>> = {};
  if (fields.publicName.trim() === "") {
    result.publicName = "公開名を入力してください。";
  }
  if (fields.instanceId === "") {
    result.instanceId = "対象 VM を選択してください。";
  }
  if (!numericPort.test(fields.port) || Number(fields.port) < 1 || Number(fields.port) > maxPort) {
    result.port = "1 から 65535 の番号を入力してください。";
  }
  return result;
};

const fieldMessage = (
  failure: ApiFailure,
  field: PublicationField,
  fallback: string,
): string | undefined => {
  const [message] = fieldErrorMessages(failure, field);
  if (message === "処理を完了できませんでした。") {
    return fallback;
  }
  return message;
};

const inputFailure = (failure: ApiFailure): PublicationFieldErrors => ({
  instanceId: fieldMessage(failure, "instanceId", "対象 VM を確認してください。"),
  port: fieldMessage(failure, "port", "ポートを確認してください。"),
  publicName: fieldMessage(failure, "publicName", "公開名の形式を確認してください。"),
});

const visibleProgress = (operation: Operation | undefined): readonly Step[] | undefined => {
  if (operation?.kind !== "create_endpoint") {
    return undefined;
  }
  return inspectProgress(operation.steps).map(({ label, state }) => ({
    label: stageLabel[label],
    state,
  }));
};

const failureNotice = (operation: Operation): PublicationNotice => {
  const label = stepLabels.get(operation.failure?.step ?? "");
  if (label === undefined) {
    return { kind: "error", title: "公開処理は完了しませんでした。" };
  }
  return { kind: "error", title: `公開処理が停止した段階: ${label}` };
};

const viewLending = (
  status: ConsoleLendingStatus | undefined,
): "active" | "paused" | "unavailable" => {
  if (status === "active" || status === "paused") {
    return status;
  }
  return "unavailable";
};

export { failureNotice, formErrors, inputFailure, viewLending, visibleProgress };
