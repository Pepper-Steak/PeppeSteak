import {
  hasAdminRole,
  memberRemoval,
  type OrganizationKind,
} from "../../../application/identity/organizationRules.ts";
import type { OrganizationMember } from "../../../application/identity/organizations.ts";
import type { AdminAction, MemberRow } from "./organizationTypes.ts";

interface MemberRowContext {
  readonly viewerId: string;
  readonly kind: OrganizationKind;
  /** 組織の管理者か貸し手として、メンバーを管理できるか。 */
  readonly manageable: boolean;
  readonly lender: boolean;
}

const adminAction = (member: OrganizationMember, context: MemberRowContext): AdminAction => {
  if (!(context.manageable && hasAdminRole(context.kind))) {
    return "none";
  }
  if (member.organizationAdminAssigned) {
    return "dismiss";
  }
  if (!member.active) {
    return "none";
  }
  return "appoint";
};

/** 行ごとに出せる操作を決める。最終判定は Backend が行う。 */
const toMemberRows = (
  members: readonly OrganizationMember[],
  context: MemberRowContext,
): readonly MemberRow[] =>
  members.map((member) => {
    let removal = memberRemoval(member, { kind: context.kind, lender: context.lender });
    if (!context.manageable) {
      removal = "none";
    }
    return {
      admin: adminAction(member, context),
      member,
      removal,
      self: member.userId === context.viewerId,
    };
  });

export type { MemberRowContext };
export { toMemberRows };
