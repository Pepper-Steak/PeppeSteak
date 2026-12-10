import type { ApiFailure, ApiResult } from "../api/ApiResult.ts";

interface PersonalRegistrationQuota {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
  readonly instanceCount: number;
  readonly publicNameCount: number;
}

interface PersonalRegistrationTerms {
  readonly expiresAt: string;
  readonly limits: PersonalRegistrationQuota;
}

interface IssuedInvitation {
  readonly userId: string;
  readonly token: string;
  readonly expiresAt: string;
}

interface BorrowerRegistrationPort {
  readonly issueInvitation: (displayName: string) => Promise<ApiResult<IssuedInvitation>>;
  readonly createPersonalLending: (
    userId: string,
    terms: PersonalRegistrationTerms,
  ) => Promise<ApiResult<string>>;
}

interface RejectedLending {
  readonly kind: "lending-rejected";
  readonly invitation: IssuedInvitation;
  readonly failure: ApiFailure;
}

type AfterInvitation =
  | RejectedLending
  | { readonly kind: "complete"; readonly invitation: IssuedInvitation; readonly lendingId: string }
  | {
      readonly kind: "verify-lending";
      readonly invitation: IssuedInvitation;
      readonly failure: ApiFailure;
    };

type RegistrationOutcome =
  | AfterInvitation
  | { readonly kind: "invitation-rejected" | "verify-user"; readonly failure: ApiFailure };

interface BorrowerRegistration {
  readonly register: (
    displayName: string,
    terms: PersonalRegistrationTerms,
  ) => Promise<RegistrationOutcome>;
  readonly retryRejectedLending: (
    rejected: RejectedLending,
    terms: PersonalRegistrationTerms,
  ) => Promise<AfterInvitation>;
}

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

const createBorrowerRegistration = (port: BorrowerRegistrationPort): BorrowerRegistration => {
  const finish = async (
    invitation: IssuedInvitation,
    terms: PersonalRegistrationTerms,
  ): Promise<AfterInvitation> => {
    const created = await port.createPersonalLending(invitation.userId, terms);
    if (created.kind === "success") {
      return { invitation, kind: "complete", lendingId: created.data };
    }
    if (isDefiniteRejection(created)) {
      return { failure: created, invitation, kind: "lending-rejected" };
    }
    // 通信断・5xx・競合では、一覧で確認してから次の操作を選ぶ。自動で再送しない。
    return { failure: created, invitation, kind: "verify-lending" };
  };

  const register = async (
    displayName: string,
    terms: PersonalRegistrationTerms,
  ): Promise<RegistrationOutcome> => {
    const issued = await port.issueInvitation(displayName);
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
    terms: PersonalRegistrationTerms,
  ): Promise<AfterInvitation> => finish(rejected.invitation, terms);

  return { register, retryRejectedLending };
};

export type { BorrowerRegistrationPort, IssuedInvitation, PersonalRegistrationTerms };
export { createBorrowerRegistration };
