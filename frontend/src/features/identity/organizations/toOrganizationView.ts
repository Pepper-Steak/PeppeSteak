import type { UseQueryResult } from "@tanstack/react-query";
import type { CurrentUser, Organization, OrganizationMember } from "../../../api/identity.ts";
import { assertNever } from "../../../lib/assertNever.ts";
import type { BorrowerOwner } from "../ownerSelection.ts";
import type {
  ApplicationFormProps,
  GitHubTool,
  InviteTool,
  MemberListState,
  MemberManagement,
  OrganizationView,
  WithdrawalState,
} from "./organizationTypes.ts";
import { toMemberRows } from "./toMemberRows.ts";

/** 表示する組織の選び方。持ち主が組織ならその組織、個人なら申請中の組織か申請のフォーム。 */
type Selection =
  | { readonly mode: "loading" }
  | { readonly mode: "error" }
  | { readonly mode: "none" }
  | { readonly mode: "pending"; readonly organization: Organization }
  | { readonly mode: "active"; readonly organization: Organization; readonly admin: boolean };

interface ViewParts {
  readonly me: CurrentUser;
  readonly list: UseQueryResult<readonly Organization[]>;
  readonly members: UseQueryResult<readonly OrganizationMember[]>;
  readonly form: ApplicationFormProps;
  readonly withdrawal: WithdrawalState;
  readonly management: MemberManagement;
  readonly invite: InviteTool;
  readonly github: GitHubTool;
}

const selectOrganization = (
  organizations: readonly Organization[] | undefined,
  me: CurrentUser,
  owner: BorrowerOwner | undefined,
): Selection => {
  if (organizations === undefined) {
    return { mode: "loading" };
  }
  if (owner?.kind === "organization") {
    const organization = organizations.find(({ id }) => id === owner.id);
    if (organization !== undefined) {
      return { admin: owner.organizationAdmin, mode: "active", organization };
    }
  }
  const pending = organizations.find(
    ({ status, applicantId }) => status === "pending" && applicantId === me.id,
  );
  if (pending !== undefined) {
    return { mode: "pending", organization: pending };
  }
  return { mode: "none" };
};

const retry =
  (query: UseQueryResult<unknown>): (() => void) =>
  (): void => {
    query.refetch().catch(() => undefined);
  };

const memberList = (
  query: UseQueryResult<readonly OrganizationMember[]>,
  rows: (members: readonly OrganizationMember[]) => MemberListState,
): MemberListState => {
  if (query.isError) {
    return { message: query.error.message, onRetry: retry(query), status: "error" };
  }
  if (query.data === undefined) {
    return { status: "loading" };
  }
  return rows(query.data);
};

const activeView = (
  selection: Extract<Selection, { readonly mode: "active" }>,
  parts: ViewParts,
): OrganizationView => {
  const { organization, admin } = selection;
  const members = memberList(parts.members, (items) => ({
    rows: toMemberRows(items, {
      kind: organization.kind,
      lender: false,
      manageable: admin,
      viewerId: parts.me.id,
    }),
    status: "ready",
  }));
  if (!admin) {
    return { members, org: "active", organization, role: "member" };
  }
  const { management, invite, github } = parts;
  return { github, invite, management, members, org: "active", organization, role: "admin" };
};

const toOrganizationView = (selection: Selection, parts: ViewParts): OrganizationView => {
  switch (selection.mode) {
    case "loading":
      return { org: "loading" };
    case "error":
      return { message: parts.list.error?.message ?? "", onRetry: retry(parts.list), org: "error" };
    case "pending":
      return { org: "pending", organization: selection.organization, withdrawal: parts.withdrawal };
    case "none":
      return {
        canApply: parts.me.canCreateOrganization,
        form: parts.form,
        hasOrganizations: parts.me.borrowers.some(({ kind }) => kind === "organization"),
        org: "none",
      };
    case "active":
      return activeView(selection, parts);
    default:
      return assertNever(selection, "組織の選択");
  }
};

const selectionFor = (
  list: UseQueryResult<readonly Organization[]>,
  me: CurrentUser,
  owner: BorrowerOwner | undefined,
): Selection => {
  if (list.isError) {
    return { mode: "error" };
  }
  return selectOrganization(list.data, me, owner);
};

export type { Selection, ViewParts };
export { selectionFor, toOrganizationView };
