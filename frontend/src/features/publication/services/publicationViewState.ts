// biome-ignore-all lint/security/noSecrets: Japanese display copy is not a credential.

import { fieldErrorMessages } from "../../../api/apiErrors.ts";
import type { ApiFailure } from "../../../api/client.ts";
import type { PublicEndpointDetail } from "../../../api/publication.ts";
import type { Step } from "../../../components/ui/Stepper/Stepper.tsx";
import type { ConsoleLendingStatus } from "../../lending/public.ts";
import type { Operation } from "../../operation/public.ts";
import { publicNameIssue } from "../publicName.ts";
import { readiness, registrationProgress } from "../readiness.ts";
import type {
  PublicationField,
  PublicationFieldErrors,
  PublicationFields,
  PublicationNotice,
} from "./publicationProps.ts";

const numericPort = /^\d{1,5}$/u;
const maxPort = 65_535;
type RegistrationStage = ReturnType<typeof registrationProgress>[number]["label"];
const stageLabel: Readonly<Record<RegistrationStage, string>> = {
  available: "利用可能",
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

const publicNameMessages = {
  empty: "公開名を入力してください。",
  format: "英小文字・数字・ハイフンで 1〜32 文字、先頭と末尾は英小文字か数字にしてください。",
  reserved: "この名前は予約されているため登録できません。",
} as const;
const publicNameError = (
  value: string,
  reservedNames?: ReadonlySet<string>,
): string | undefined => {
  const issue = publicNameIssue(value, reservedNames);
  if (issue === undefined) {
    return undefined;
  }
  return publicNameMessages[issue];
};

const formErrors = (
  fields: PublicationFields,
  reservedNames?: ReadonlySet<string>,
): PublicationFieldErrors => {
  const result: Partial<Record<PublicationField, string>> = {};
  const nameError = publicNameError(fields.publicName, reservedNames);
  if (nameError !== undefined) {
    result.publicName = nameError;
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

/**
 * 登録の段階の表示。止まった段階があれば段階の表示は出さず、失敗の帯（failureNotice）に任せる。
 * 進行中の表示と失敗の帯が食い違わないようにするため。
 */
const visibleProgress = (
  operation: Operation | undefined,
  endpoint?: PublicEndpointDetail,
): readonly Step[] | undefined => {
  if (operation?.kind !== "create_endpoint") {
    return undefined;
  }
  const stages = registrationProgress(operation.steps, endpoint && readiness(endpoint));
  const steps: Step[] = [];
  for (const { label, state } of stages) {
    if (state === "failed") {
      return undefined;
    }
    steps.push({ label: stageLabel[label], state });
  }
  return steps;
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

export { failureNotice, formErrors, inputFailure, publicNameError, viewLending, visibleProgress };
