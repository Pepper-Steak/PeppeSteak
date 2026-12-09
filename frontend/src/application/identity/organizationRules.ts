import {
  type GoogleAccountMode as AccountMode,
  type GoogleAccounts as AccountPolicy,
  type RemovalContext as Context,
  type ApplicationErrors as DraftErrors,
  type ApplicationField as DraftField,
  type ApplicationDraft as DraftValue,
  hasAdminRole as domainHasAdminRole,
  hasDraftInput as domainHasDraftInput,
  memberRemoval as domainMemberRemoval,
  toGoogleAccounts as domainToGoogleAccounts,
  validateApplication as domainValidateApplication,
  type OrganizationKind as Kind,
  type MemberRemoval as Removal,
  type MembershipRoute as Route,
  type MemberRoutes as Routes,
} from "../../domain/identity/organization.ts";

type ApplicationDraft = DraftValue;
type ApplicationErrors = DraftErrors;
type ApplicationField = DraftField;
type GoogleAccountMode = AccountMode;
type GoogleAccounts = AccountPolicy;
type MemberRemoval = Removal;
type MembershipRoute = Route;
type OrganizationKind = Kind;

/** 申請の入力を確かめる（domain の規則を画面に公開する）。 */
const validateApplication = (draft: ApplicationDraft): ApplicationErrors =>
  domainValidateApplication(draft);

const hasDraftInput = (draft: ApplicationDraft): boolean => domainHasDraftInput(draft);

const toGoogleAccounts = (mode: GoogleAccountMode, domain: string): GoogleAccounts =>
  domainToGoogleAccounts(mode, domain);

const memberRemoval = (member: Routes, context: Context): MemberRemoval =>
  domainMemberRemoval(member, context);

const hasAdminRole = (kind: OrganizationKind): boolean => domainHasAdminRole(kind);

export type {
  ApplicationDraft,
  ApplicationErrors,
  ApplicationField,
  GoogleAccountMode,
  GoogleAccounts,
  MemberRemoval,
  MembershipRoute,
  OrganizationKind,
};
export { hasAdminRole, hasDraftInput, memberRemoval, toGoogleAccounts, validateApplication };
