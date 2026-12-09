import { describe, expect, it } from "vitest";
import type { OrganizationMember } from "../../../application/identity/organizations.ts";
import { toMemberRows } from "./toMemberRows.ts";

describe("所属が切れたメンバーの管理者操作", () => {
  const expiredMember = (isOrganizationAdmin: boolean): OrganizationMember => ({
    active: false,
    displayName: "Bob",
    memberships: [
      {
        active: false,
        route: "workspace_domain",
        verifiedAt: "2026-11-01T00:00:00Z",
      },
    ],
    organizationAdmin: false,
    organizationAdminAssigned: isOrganizationAdmin,
    userId: "bob",
  });

  it("管理者ではないメンバーには指名を出さず、期限切れの管理者は解除できる", () => {
    const context = {
      kind: "invitation",
      lender: false,
      manageable: true,
      viewerId: "alice",
    } as const;

    expect(toMemberRows([expiredMember(false)], context).at(0)?.admin).toBe("none");
    expect(toMemberRows([expiredMember(true)], context).at(0)?.admin).toBe("dismiss");
  });
});
