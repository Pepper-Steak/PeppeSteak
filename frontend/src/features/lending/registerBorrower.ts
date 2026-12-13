import type { ApiFailure } from "../../api/client.ts";
import {
  createPersonalLending,
  type IssuedBorrowerInvitation,
  issueBorrowerInvitation,
  type LendingTerms,
} from "../../api/lending.ts";

interface RejectedLending {
  readonly kind: "lending-rejected";
  readonly invitation: IssuedBorrowerInvitation;
  readonly failure: ApiFailure;
}

type AfterInvitation =
  | RejectedLending
  | {
      readonly kind: "complete";
      readonly invitation: IssuedBorrowerInvitation;
      readonly lendingId: string;
    }
  | {
      readonly kind: "verify-lending";
      readonly invitation: IssuedBorrowerInvitation;
      readonly failure: ApiFailure;
    };

type RegistrationOutcome =
  | AfterInvitation
  | { readonly kind: "invitation-rejected" | "verify-user"; readonly failure: ApiFailure };

const conflict = 409;
const clientErrorMin = 400;
const serverErrorMin = 500;
/**
 * 何も作られていないと確定した応答（入力エラー・認証・権限・対象なしなど）。
 * 通信断・想定外の応答・5xx・競合の 409 は、作られたかどうかが分からないので含めない。
 */
const isDefiniteRejection = (failure: ApiFailure): boolean =>
  failure.kind === "problem" &&
  failure.status >= clientErrorMin &&
  failure.status < serverErrorMin &&
  failure.status !== conflict;

const finish = async (
  invitation: IssuedBorrowerInvitation,
  terms: LendingTerms,
): Promise<AfterInvitation> => {
  const created = await createPersonalLending(invitation.userId, terms);
  if (created.kind === "success") {
    return { invitation, kind: "complete", lendingId: created.data };
  }
  if (isDefiniteRejection(created)) {
    return { failure: created, invitation, kind: "lending-rejected" };
  }
  // 通信断・5xx・競合では、一覧で確認してから次の操作を選ぶ。自動で再送しない。
  return { failure: created, invitation, kind: "verify-lending" };
};

const registerBorrower = async (
  displayName: string,
  terms: LendingTerms,
): Promise<RegistrationOutcome> => {
  const issued = await issueBorrowerInvitation(displayName);
  if (issued.kind === "success") {
    return finish(issued.data, terms);
  }
  if (isDefiniteRejection(issued)) {
    return { failure: issued, kind: "invitation-rejected" };
  }
  return { failure: issued, kind: "verify-user" };
};

const retryRejectedLending = (
  rejected: RejectedLending,
  terms: LendingTerms,
): Promise<AfterInvitation> => finish(rejected.invitation, terms);

export { registerBorrower, retryRejectedLending };
