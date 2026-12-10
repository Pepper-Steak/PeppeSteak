// biome-ignore-all lint/security/noSecrets: 貸出条件のエラー表示で秘密情報ではない。
import type { ApiFailure } from "../../../application/api/ApiResult.ts";
import type {
  BorrowerLending,
  GuardedTermsUpdate,
} from "../../../application/lending/lenderBorrowers.ts";
import type {
  LendingTermsErrors,
  LendingTermsField,
  LendingTermsInput,
  LendingTermsPatch,
} from "../../../application/lending/lendingTermsRules.ts";
import { apiFailureMessage } from "../../api/apiErrors.ts";

const countdownMs = 10_000;
const undoFor = (
  before: BorrowerLending,
  after: BorrowerLending,
  patch: LendingTermsPatch,
): GuardedTermsUpdate => {
  const reverse: { expiresAt?: string; limits?: BorrowerLending["limits"] } = {};
  if (patch.expiresAt !== undefined) {
    reverse.expiresAt = before.expiresAt;
  }
  if (patch.limits !== undefined) {
    reverse.limits = before.limits;
  }
  return { before: after, patch: reverse };
};

const problems: Readonly<Record<string, string>> = {
  "lending.expires_at_not_future": "期限には未来の日付を入力してください。",
  "lending.invalid_expiry": "期限を YYYY-MM-DD の形式で入力してください。",
  "lending.invalid_limits": "上限の入力を確認してください。",
  "lending.limits_below_usage": "上限は現在の使用量以上にしてください。",
  "lending.not_modifiable": "この貸出は終了処理中または終了済みです。",
};

const failureText = (failure: ApiFailure): string => {
  if (failure.kind === "problem") {
    return problems[failure.code] ?? apiFailureMessage(failure);
  }
  return apiFailureMessage(failure);
};
const messages: Readonly<Record<LendingTermsField, string>> = {
  cpuCores: "1 以上の整数を入力してください。",
  expiresOn: "期限を YYYY-MM-DD の形式で入力してください。",
  instanceCount: "1 以上の整数を入力してください。",
  memoryGiB: "1 以上の整数を入力してください。",
  publicNameCount: "0 以上の整数を入力してください。",
  storageGiB: "1 以上の整数を入力してください。",
};

const viewErrors = (errors: LendingTermsErrors): Partial<Record<LendingTermsField, string>> => {
  const result: Partial<Record<LendingTermsField, string>> = {};
  const fields: readonly LendingTermsField[] = [
    "expiresOn",
    "cpuCores",
    "memoryGiB",
    "storageGiB",
    "instanceCount",
    "publicNameCount",
  ];
  for (const field of fields) {
    if (errors[field] === "past") {
      result[field] = "今日の終了時刻以降の期限を指定してください。";
    } else if (errors[field] !== undefined) {
      result[field] = messages[field];
    }
  }
  return result;
};

interface Editor {
  readonly input: LendingTermsInput;
  readonly errors: Partial<Record<LendingTermsField, string>>;
  readonly message: string | undefined;
  readonly failure: ApiFailure | undefined;
  readonly busy: boolean;
  readonly didUndo: boolean;
  readonly undo: { readonly until: number; readonly run: () => void } | undefined;
  readonly change: (key: LendingTermsField, value: string) => void;
  readonly save: () => void;
  readonly refresh: () => void;
}

export type { Editor };
export { countdownMs, failureText, undoFor, viewErrors };
