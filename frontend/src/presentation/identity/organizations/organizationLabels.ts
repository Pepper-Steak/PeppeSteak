import type {
  GoogleAccounts,
  MembershipRoute,
  OrganizationKind,
} from "../../../application/identity/organizationRules.ts";
import type { OrganizationMember } from "../../../application/identity/organizations.ts";

const routeLabels: ReadonlyMap<MembershipRoute, string> = new Map<MembershipRoute, string>([
  ["github_org", "GitHub の Org"],
  ["invitation", "招待"],
  ["workspace_domain", "Workspace 全体"],
]);

const kindLabels: ReadonlyMap<OrganizationKind, string> = new Map<OrganizationKind, string>([
  ["github_org", "GitHub の Org 連携"],
  ["invitation", "招待制"],
]);

const roleLabels: Readonly<Record<"admin" | "member", string>> = {
  admin: "組織の管理者",
  member: "メンバー",
};

const routeText = (member: Pick<OrganizationMember, "memberships">): string =>
  member.memberships.map(({ route }) => routeLabels.get(route) ?? route).join("、");

const roleText = (member: Pick<OrganizationMember, "organizationAdmin">): string => {
  if (member.organizationAdmin) {
    return roleLabels.admin;
  }
  return roleLabels.member;
};

const kindText = (kind: OrganizationKind): string => kindLabels.get(kind) ?? kind;

const googleText = (google: GoogleAccounts | undefined): string => {
  if (google === undefined) {
    return "—";
  }
  if (google.mode === "workspace") {
    return `Workspace 全体（${google.domain ?? ""}）`;
  }
  return "招待した人だけ";
};

const memberCountText = (count: number): string => `${count} 人`;

/** 招待リンク。受け入れの画面（#100）が token をこの形で受け取る。 */
const invitationUrl = (origin: string, token: string): string =>
  `${origin}/console/invitations/accept#token=${encodeURIComponent(token)}`;

export { googleText, invitationUrl, kindText, memberCountText, roleText, routeText };
