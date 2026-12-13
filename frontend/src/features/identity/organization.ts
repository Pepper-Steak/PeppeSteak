import type {
  GoogleAccountMode as ApiGoogleAccountMode,
  GoogleAccounts as ApiGoogleAccounts,
  MembershipRoute as ApiMembershipRoute,
  OrganizationKind as ApiOrganizationKind,
  OrganizationStatus as ApiOrganizationStatus,
} from "../../api/identity.ts";

type OrganizationKind = ApiOrganizationKind;
type OrganizationStatus = ApiOrganizationStatus;
type MembershipRoute = ApiMembershipRoute;
type GoogleAccountMode = ApiGoogleAccountMode;

type GoogleAccounts = ApiGoogleAccounts;

/** メンバーの行に出す「外す」操作の種類（D-78、D-80）。 */
type MemberRemoval = "remove" | "exclude" | "none";

interface MemberRoutes {
  readonly memberships: readonly { readonly route: MembershipRoute }[];
}

interface RemovalContext {
  readonly kind: OrganizationKind;
  /** 貸し手として操作しているか。 */
  readonly lender: boolean;
}

interface ApplicationDraft {
  readonly name: string;
  readonly purpose: string;
  readonly googleMode: GoogleAccountMode;
  readonly domain: string;
}

type ApplicationField = "name" | "purpose" | "domain";
type ApplicationProblem = "required" | "tooLong" | "invalidDomain";
type ApplicationErrors = Partial<Record<ApplicationField, ApplicationProblem>>;

const organizationNameMaxLength = 64;
const organizationPurposeMaxLength = 500;
const maxWorkspaceDomainLength = 253;
const domainPattern =
  /^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/u;

const hasRoute = (member: MemberRoutes, route: MembershipRoute): boolean =>
  member.memberships.some((membership) => membership.route === route);

/**
 * Workspace の経路の人は外すと除外になる。GitHub の Org の経路だけの人は GitHub の側で外す。
 * GitHub の Org 連携の組織に招待の経路で残った人は、貸し手だけが外せる。最終判定は Backend が行う。
 */
const memberRemoval = (member: MemberRoutes, context: RemovalContext): MemberRemoval => {
  if (context.kind === "github_org" && !context.lender) {
    return "none";
  }
  if (hasRoute(member, "workspace_domain")) {
    return "exclude";
  }
  if (hasRoute(member, "invitation")) {
    return "remove";
  }
  return "none";
};

/** 組織の管理者を置けるのは招待制の組織だけ（D-82）。 */
const hasAdminRole = (kind: OrganizationKind): boolean => kind === "invitation";

const codePointPattern = /./gsu;

const codePointCount = (value: string): number => value.match(codePointPattern)?.length ?? 0;

const textProblem = (
  value: string,
  maxLength: number,
): Exclude<ApplicationProblem, "invalidDomain"> | undefined => {
  if (value.trim() === "") {
    return "required";
  }
  if (codePointCount(value) > maxLength) {
    return "tooLong";
  }
  return undefined;
};

const domainProblem = (
  draft: ApplicationDraft,
): Exclude<ApplicationProblem, "tooLong"> | undefined => {
  if (draft.googleMode !== "workspace") {
    return undefined;
  }
  const domain = draft.domain.trim().toLowerCase();
  if (domain === "") {
    return "required";
  }
  if (domain.length > maxWorkspaceDomainLength || !domainPattern.test(domain)) {
    return "invalidDomain";
  }
  return undefined;
};

const definedProblems = (
  entries: readonly (readonly [ApplicationField, ApplicationProblem | undefined])[],
): ApplicationErrors => {
  const errors: ApplicationErrors = {};
  for (const [field, problem] of entries) {
    if (problem !== undefined) {
      errors[field] = problem;
    }
  }
  return errors;
};

/** 申請の入力を確かめる。画面の案内のためで、最終判定は Backend が行う。 */
const validateApplication = (draft: ApplicationDraft): ApplicationErrors =>
  definedProblems([
    ["name", textProblem(draft.name, organizationNameMaxLength)],
    ["purpose", textProblem(draft.purpose, organizationPurposeMaxLength)],
    ["domain", domainProblem(draft)],
  ]);

const toGoogleAccounts = (mode: GoogleAccountMode, domain: string): GoogleAccounts => {
  if (mode === "workspace") {
    return { domain: domain.trim().toLowerCase(), mode };
  }
  return { domain: undefined, mode };
};

/** 入力がどこか1つでもあるか。下書きとして残すかどうかに使う。 */
const hasDraftInput = (draft: ApplicationDraft): boolean =>
  draft.name.trim() !== "" || draft.purpose.trim() !== "" || draft.domain.trim() !== "";

export type {
  ApplicationDraft,
  ApplicationErrors,
  ApplicationField,
  ApplicationProblem,
  GoogleAccountMode,
  GoogleAccounts,
  MemberRemoval,
  MemberRoutes,
  MembershipRoute,
  OrganizationKind,
  OrganizationStatus,
  RemovalContext,
};
export {
  hasAdminRole,
  hasDraftInput,
  memberRemoval,
  organizationNameMaxLength,
  organizationPurposeMaxLength,
  toGoogleAccounts,
  validateApplication,
};
