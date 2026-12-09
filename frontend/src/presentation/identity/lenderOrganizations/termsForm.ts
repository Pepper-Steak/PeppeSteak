import type {
  ApprovalOutcome,
  OrganizationSettingsUpdate,
} from "../../../application/identity/lenderOrganizations.ts";
import {
  type GoogleAccountMode,
  toGoogleAccounts,
  validateApplication,
} from "../../../application/identity/organizationRules.ts";
import type { Organization } from "../../../application/identity/organizations.ts";
import type {
  LendingTermsErrors,
  LendingTermsField,
  LendingTermsInput,
  LendingTermsResult,
} from "../../../application/lending/lendingTermsRules.ts";
import { apiFailureMessage } from "../../api/apiErrors.ts";
import type { OutcomeNotice } from "./lenderOrganizationTypes.ts";

interface GoogleInput {
  readonly mode: GoogleAccountMode;
  readonly domain: string;
  readonly canCreate: boolean;
}

const defaultTerms: LendingTermsInput = {
  cpuCores: "4",
  expiresOn: "",
  instanceCount: "4",
  memoryGiB: "8",
  publicNameCount: "2",
  storageGiB: "100",
};

const termsMessages: Readonly<Record<LendingTermsField, string>> = {
  cpuCores: "1 以上の整数を入力してください。",
  expiresOn: "期限を YYYY-MM-DD の形で入力してください。",
  instanceCount: "1 以上の整数を入力してください。",
  memoryGiB: "1 以上の整数を入力してください。",
  publicNameCount: "0 以上の整数を入力してください。",
  storageGiB: "1 以上の整数を入力してください。",
};
const pastMessage = "期限には今日より後の日を入力してください。";
const domainMessage = "Workspace のドメインを確認してください。例: lab.example.ac.jp";

const termsFields: readonly LendingTermsField[] = [
  "cpuCores",
  "memoryGiB",
  "storageGiB",
  "instanceCount",
  "publicNameCount",
  "expiresOn",
];

const termsErrorMessages = (
  errors: LendingTermsErrors,
): Partial<Record<LendingTermsField, string>> => {
  const messages: Partial<Record<LendingTermsField, string>> = {};
  for (const field of termsFields) {
    const problem = errors[field];
    if (problem === "past") {
      messages[field] = pastMessage;
    } else if (problem !== undefined) {
      messages[field] = termsMessages[field];
    }
  }
  return messages;
};

const termsErrors = (result: LendingTermsResult): LendingTermsErrors => {
  if (result.valid) {
    return {};
  }
  return result.errors;
};

/** 承認の希望を初期値にする。申請者の希望を、貸し手が承認のときに決め直す（D-78）。 */
const googleFromApplication = (organization: Organization): GoogleInput => ({
  canCreate: false,
  domain: organization.googleAccounts?.domain ?? "",
  mode: organization.googleAccounts?.mode ?? "invited_only",
});

const domainError = (google: GoogleInput): typeof domainMessage | undefined => {
  const errors = validateApplication({
    domain: google.domain,
    googleMode: google.mode,
    name: "-",
    purpose: "-",
  });
  if (errors.domain === undefined) {
    return undefined;
  }
  return domainMessage;
};

const approval = (
  google: GoogleInput,
): {
  readonly googleAccounts: ReturnType<typeof toGoogleAccounts>;
  readonly workspaceMembersCanCreateOrganizations: boolean;
} => ({
  googleAccounts: toGoogleAccounts(google.mode, google.domain),
  workspaceMembersCanCreateOrganizations: google.canCreate,
});

const settingsChanges = (before: GoogleInput, after: GoogleInput): OrganizationSettingsUpdate => {
  const previous = approval(before);
  const next = approval(after);
  const changes: {
    googleAccounts?: typeof next.googleAccounts;
    workspaceMembersCanCreateOrganizations?: boolean;
  } = {};
  if (
    previous.googleAccounts.mode !== next.googleAccounts.mode ||
    previous.googleAccounts.domain !== next.googleAccounts.domain
  ) {
    changes.googleAccounts = next.googleAccounts;
  }
  if (
    previous.workspaceMembersCanCreateOrganizations !== next.workspaceMembersCanCreateOrganizations
  ) {
    changes.workspaceMembersCanCreateOrganizations = next.workspaceMembersCanCreateOrganizations;
  }
  return changes;
};

const outcomeNotice = (
  outcome: ApprovalOutcome,
  name: string,
  action: "approve" | "lend",
): OutcomeNotice => {
  if (outcome.kind === "lendingFailed") {
    return { kind: "lendingFailed", message: apiFailureMessage(outcome.failure), name };
  }
  if (action === "lend") {
    return { kind: "lendingAttached", name };
  }
  return { kind: "lent", name };
};

/** 承認そのものが失敗したら、パネルの中に理由を出す。 */
const approvalError = (outcome: ApprovalOutcome | undefined): string | undefined => {
  if (outcome?.kind === "approvalFailed") {
    return apiFailureMessage(outcome.failure);
  }
  return undefined;
};

const attachmentError = (outcome: ApprovalOutcome | undefined): string | undefined => {
  if (outcome?.kind === "lendingFailed") {
    return apiFailureMessage(outcome.failure);
  }
  return undefined;
};

export type { GoogleInput };
export {
  approval,
  approvalError,
  attachmentError,
  defaultTerms,
  domainError,
  googleFromApplication,
  outcomeNotice,
  settingsChanges,
  termsErrorMessages,
  termsErrors,
};
