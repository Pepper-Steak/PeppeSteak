import type { ApiFailure, ApiResult } from "../../application/api/ApiResult.ts";

const messages = new Map<string, string>([
  ["api.not_implemented", "この操作はまだ利用できません。"],
  ["auth.invalid_session", "もう一度ログインしてください。"],
  ["auth.owner_required", "この操作を行う権限がありません。"],
  ["auth.unauthenticated", "ログインしてください。"],
  ["borrower.not_found", "指定した持ち主が見つかりません。"],
  ["internal", "サーバーで問題が起きました。"],
  ["lending.expired", "貸出の期限が切れています。"],
  ["lending.not_found", "貸出が見つかりません。"],
  ["lending.quota_exceeded", "貸出の上限に達しています。"],
  ["operation.not_found", "操作が見つかりません。"],
  ["operation.not_retryable", "この操作は現在再試行できません。"],
  ["request.concurrent_update", "ほかの操作で更新されました。最新の状態を確認してください。"],
  ["request.cross_origin", "この画面から操作を送信できませんでした。"],
  ["request.idempotency_mismatch", "送信済みの依頼と内容が異なります。"],
  ["request.invalid_idempotency_key", "依頼を識別できませんでした。"],
  ["request.required_field", "入力してください。"],
  ["ssh_key.already_registered", "この公開鍵はすでに登録されています。"],
  ["ssh_key.invalid_name", "鍵の名前を1〜64文字で入力してください。"],
  ["ssh_key.limit_reached", "登録できる公開鍵の上限に達しています。"],
  ["ssh_key.malformed", "公開鍵の内容を確認してください。"],
  ["ssh_key.not_found", "指定した公開鍵が見つかりません。"],
  ["ssh_key.private_key", "秘密鍵ではなく公開鍵を入力してください。"],
  ["ssh_key.unsupported_type", "Ed25519 の公開鍵を入力してください。"],
]);
const firstClientErrorStatus = 400;
const firstServerErrorStatus = 500;

export const problemMessage = (code: string): string =>
  messages.get(code) ?? "処理を完了できませんでした。";

export const fieldErrorMessages = (error: ApiFailure, field: string): readonly string[] => {
  if (error.kind === "problem") {
    return error.errors
      .filter((item) => item.field === field)
      .map(({ code }) => problemMessage(code));
  }
  return [];
};

export const apiFailureMessage = (error: ApiFailure): string => {
  switch (error.kind) {
    case "problem":
      return problemMessage(error.code);
    case "network":
      return "通信できませんでした。接続を確認してください。";
    default:
      return "サーバーから予期しない応答が返りました。";
  }
};

export class ApiQueryError extends Error {
  readonly failure: ApiFailure;

  constructor(failure: ApiFailure) {
    super(apiFailureMessage(failure));
    this.name = "ApiQueryError";
    this.failure = failure;
  }
}

export const isDefinitiveApiRejection = (error: unknown): boolean => {
  if (!(error instanceof ApiQueryError) || error.failure.kind === "network") {
    return false;
  }
  const { status } = error.failure;
  return (
    status !== undefined && status >= firstClientErrorStatus && status < firstServerErrorStatus
  );
};

export const unwrapApiResult = <T>(result: ApiResult<T>): T => {
  if (result.kind === "success") {
    return result.data;
  }
  throw new ApiQueryError(result);
};
