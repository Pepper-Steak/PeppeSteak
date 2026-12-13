// biome-ignore-all lint/security/noSecrets: 合成の応答と日本語のテスト名を使う。
// biome-ignore-all lint/nursery/noNull: API の契約が verifiedAt を null で返す。
import { fireEvent, screen, within } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { browserOwnerPreference } from "../../../shell/layouts/consolePreferences.ts";
import { listenConsole, ok, organization, personal } from "../../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";
import { ownerKey } from "../ownerSelection.ts";

type Organization = components["schemas"]["Organization"];
type Member = components["schemas"]["OrganizationMember"];

const created = 201;
const organizationsUrl = `${mockApiOrigin}/api/v1/organizations`;
const membersUrl = `${organizationsUrl}/${organization.id}/members`;

const pendingLab: Organization = {
  applicantId: personal.id,
  createdAt: "2026-12-01T00:00:00Z",
  googleAccounts: { mode: "invited_only" },
  id: "org_new",
  kind: "invitation",
  memberCount: 1,
  name: "ml-lab",
  purpose: "研究",
  status: "pending",
  workspaceMembersCanCreateOrganizations: false,
};

const approvedLab: Organization = {
  ...pendingLab,
  id: organization.id,
  name: organization.displayName,
  status: "approved",
};

const members: Member[] = [
  {
    active: true,
    displayName: personal.displayName,
    memberships: [{ active: true, route: "invitation", verifiedAt: null }],
    organizationAdmin: true,
    organizationAdminAssigned: true,
    userId: personal.id,
  },
  {
    active: true,
    displayName: "Bob",
    memberships: [{ active: true, route: "invitation", verifiedAt: null }],
    organizationAdmin: false,
    organizationAdminAssigned: false,
    userId: "bob",
  },
];

const me = (borrowers: components["schemas"]["Borrower"][]): HttpHandler =>
  mockApiJson("get", "/me", ok, {
    body: {
      borrowers,
      canCreateOrganization: true,
      displayName: personal.displayName,
      id: personal.id,
      role: "borrower",
    },
  });

const withServer = async (handlers: HttpHandler[], action: () => Promise<void>): Promise<void> => {
  const server = listenConsole(...handlers);
  try {
    await action();
  } finally {
    localStorage.clear();
    server.close();
  }
};

const fillApplication = (): void => {
  fireEvent.change(screen.getByLabelText("組織の名前"), { target: { value: "ml-lab" } });
  fireEvent.change(screen.getByLabelText("目的"), { target: { value: "研究" } });
};

describe("組織の画面のコンテナ（申請）", () => {
  it("申請を送ると、承認待ちの表示に変わる", async () => {
    const state: { stored: Organization[]; body: unknown } = { body: undefined, stored: [] };
    const handlers = [
      me([personal]),
      http.get(organizationsUrl, () => HttpResponse.json({ items: state.stored })),
      http.post(organizationsUrl, async ({ request }) => {
        state.body = await request.json();
        state.stored = [pendingLab];
        return HttpResponse.json(pendingLab, { status: created });
      }),
    ];
    await withServer(handlers, async () => {
      renderConsole("/console/borrower/organizations");
      await screen.findByLabelText("組織の名前");
      fillApplication();
      fireEvent.click(screen.getByRole("button", { name: "組織を申請" }));
      expect(await screen.findByText("ml-lab の申請は、貸し手の承認待ちです")).toBeDefined();
      expect(state.body).toStrictEqual({
        googleAccounts: { mode: "invited_only" },
        name: "ml-lab",
        purpose: "研究",
      });
    });
  });

  it("入力が足りないまま送ると、API を呼ばずに欄に理由を出す", async () => {
    let hasPosted = false;
    const handlers = [
      me([personal]),
      mockApiJson("get", "/organizations", ok, { body: { items: [] } }),
      http.post(organizationsUrl, () => {
        hasPosted = true;
        return HttpResponse.json(pendingLab, { status: created });
      }),
    ];
    await withServer(handlers, async () => {
      renderConsole("/console/borrower/organizations");
      fireEvent.click(await screen.findByRole("button", { name: "組織を申請" }));
      expect(await screen.findByText("組織の名前を入力してください。")).toBeDefined();
      expect(hasPosted).toBe(false);
    });
  });

  it("入力は下書きとして残り、次に開いたときに戻る", async () => {
    const handlers = [
      me([personal]),
      mockApiJson("get", "/organizations", ok, { body: { items: [] } }),
    ];
    await withServer(handlers, async () => {
      const first = renderConsole("/console/borrower/organizations");
      await screen.findByLabelText("組織の名前");
      fillApplication();
      first.unmount();
      renderConsole("/console/borrower/organizations");
      expect(await screen.findByText("前回の下書きを戻しました")).toBeDefined();
      expect(screen.getByLabelText("組織の名前")).toHaveProperty("value", "ml-lab");
    });
  });
});

const adminHandlers = (...extra: HttpHandler[]): HttpHandler[] => {
  browserOwnerPreference.save(personal.id, ownerKey(organization));
  return [
    me([personal, organization]),
    mockApiJson("get", "/organizations", ok, { body: { items: [approvedLab] } }),
    http.get(membersUrl, () => HttpResponse.json({ items: members })),
    ...extra,
  ];
};

describe("組織の画面のコンテナ（組織の管理者）", () => {
  it("組織を選ぶとメンバーを出し、組織の管理者に指名できる", async () => {
    const patched: unknown[] = [];
    const handlers = adminHandlers(
      http.patch(`${membersUrl}/bob`, async ({ request }) => {
        patched.push(await request.json());
        return HttpResponse.json({
          ...members[1],
          organizationAdmin: true,
          organizationAdminAssigned: true,
        });
      }),
    );
    await withServer(handlers, async () => {
      renderConsole("/console/borrower/organizations");
      const table = await screen.findByRole("table", { name: "メンバー" });
      fireEvent.click(within(table).getByRole("button", { name: "管理者に指名" }));
      await screen.findByRole("table", { name: "メンバー" });
      expect(await screen.findByText("Bob")).toBeDefined();
      await expect.poll(() => patched).toStrictEqual([{ organizationAdmin: true }]);
      await expect
        .poll(() =>
          within(table).getByRole("button", { name: "管理者に指名" }).getAttribute("aria-busy"),
        )
        .toBe("false");
    });
  });
});

describe("組織の画面のコンテナ（メンバーを加える）", () => {
  it("招待リンクを発行して、リンクを出す", async () => {
    const handlers = adminHandlers(
      mockApiJson("post", "/organizations/{organizationId}/invitations", created, {
        body: {
          displayName: "Carol",
          invitation: {
            expiresAt: "2026-12-11T00:00:00Z",
            token: "token-for-carol-with-at-least-32",
          },
          userId: "user_carol",
        },
      }),
    );
    await withServer(handlers, async () => {
      renderConsole("/console/borrower/organizations");
      fireEvent.change(await screen.findByLabelText("招待する人の名前"), {
        target: { value: "Carol" },
      });
      fireEvent.click(screen.getByRole("button", { name: "招待リンクを発行" }));
      expect(await screen.findByText("Carol さんの招待リンクを発行しました")).toBeDefined();
      expect(String(screen.getByLabelText("招待リンク").getAttribute("value"))).toContain(
        "token=token-for-carol-with-at-least-32",
      );
    });
  });

  it("見つからない GitHub のユーザー名では理由を出す", async () => {
    const handlers = adminHandlers(
      http.get(`${organizationsUrl}/${organization.id}/github-users/:username`, () =>
        HttpResponse.json(
          { code: "github_user.not_found", detail: "not found", status: 404, title: "Not Found" },
          { headers: { "Content-Type": "application/problem+json" }, status: 404 },
        ),
      ),
    );
    await withServer(handlers, async () => {
      renderConsole("/console/borrower/organizations");
      fireEvent.change(await screen.findByLabelText("GitHub のユーザー名"), {
        target: { value: "ghost" },
      });
      fireEvent.click(screen.getByRole("button", { name: "相手を確かめる" }));
      expect(
        await screen.findByText("GitHub にそのユーザー名のアカウントがありません。"),
      ).toBeDefined();
    });
  });
});
