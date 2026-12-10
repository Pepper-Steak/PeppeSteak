import type { LendingEndImpact } from "../../../application/lending/lendingEnd.ts";
import type { Operation } from "../../../application/operation/operation.ts";
import type { PollingResult } from "../../../application/operation/pollOperation.ts";
import { problemMessage } from "../../api/apiErrors.ts";
import type { ConfirmFact } from "../../ui/ConfirmPanel/ConfirmPanel.tsx";
import type { Step, StepState } from "../../ui/Stepper/Stepper.tsx";
import type { Progress } from "./lendingEndProps.ts";

const requiredSteps = [
  { label: "公開の停止", names: ["remove_routes", "delete_dns_records", "block_bastion"] },
  { label: "VM の停止", names: ["power_off_instances"] },
  { label: "冷却", names: ["start_cooldown"] },
] as const;

const describeNames = (names: readonly string[]): string => {
  if (names.length === 0) {
    return "対象なし";
  }
  return names.join("、");
};

const confirmationFacts = ({
  instances,
  name,
  publications,
}: LendingEndImpact): readonly ConfirmFact[] => [
  { detail: name, term: "借り手" },
  { detail: "新しい SSH 接続ができなくなります。", lost: true, term: "SSH 接続" },
  { detail: describeNames(publications), lost: true, term: "停止する公開サービス" },
  { detail: describeNames(instances), lost: true, term: "停止する VM" },
  { detail: describeNames(instances), term: "残るディスク（VM 名）" },
  { detail: describeNames(publications), term: "冷却期間に入る公開名" },
];

const progressStep = (operation: Operation, names: readonly string[]): StepState => {
  if (
    operation.status === "succeeded" ||
    names.every((name) =>
      operation.steps.some((step) => step.name === name && step.status === "succeeded"),
    )
  ) {
    return "done";
  }
  if (operation.steps.some((step) => names.includes(step.name) && step.status === "running")) {
    return "now";
  }
  return "later";
};

const asSteps = (operation: Operation): readonly Step[] =>
  requiredSteps.map(({ label, names }) => ({ label, state: progressStep(operation, names) }));

const failureDetail = ({ failure }: Operation): string => {
  if (failure !== undefined) {
    const label = requiredSteps.find(({ names }: { readonly names: readonly string[] }) =>
      names.includes(failure.step),
    )?.label;
    if (label !== undefined) {
      return `${label}で止まりました: ${problemMessage(failure.code)}`;
    }
    return problemMessage(failure.code);
  }
  return "処理履歴で状態を確認してください。";
};

const asProgress = (
  operation: Operation,
  result: PollingResult | undefined,
  resume: () => void,
): Progress => {
  const common = { kind: "running", steps: asSteps(operation) } as const;
  if (operation.status === "succeeded") {
    return {
      ...common,
      detail: undefined,
      message: "貸出を終了しました。",
      onContinue: undefined,
      tone: "success",
    };
  }
  if (operation.status !== "pending" && operation.status !== "running") {
    return {
      ...common,
      detail: failureDetail(operation),
      message: "貸出の終了が完了しませんでした。",
      onContinue: undefined,
      tone: "error",
    };
  }
  if (result?.kind === "timedOut" || result?.kind === "unavailable") {
    return {
      ...common,
      detail: "終了の依頼は送信済みです。進み具合だけを再確認できます。",
      message: "進み具合を確認できませんでした。",
      onContinue: resume,
      tone: "error",
    };
  }
  return {
    ...common,
    detail: undefined,
    message: "貸出の終了を受け付けました。",
    onContinue: undefined,
    tone: "note",
  };
};

export { asProgress, confirmationFacts };
