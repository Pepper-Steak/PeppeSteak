// biome-ignore-all lint/security/noSecrets: 合成の応答と日本語のテスト名を使う。
import { fireEvent, screen, within } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

type Organization = components["schemas"]["Organization"];

const created = 201;
const conflict = 409;
const api = `${mockApiOrigin}/api/v1`;

const application: Organization = {
  applicantId: "kato",
  createdAt: "2026-12-07T03:00:00Z",
  googleAccounts: { mode: "invited_only" },
  id: "org_lab",
  kind: "invitation",
  memberCount: 1,
  name: "ml-lab",
  purpose: "研究",
  status: "pending",
  workspaceMembersCanCreateOrganizations: false,
};

const zero = { cpuCores: 0, instanceCount: 0, memoryMiB: 0, publicNameCount: 0, storageGiB: 0 };
const lending: components["schemas"]["Lending"] = {
  borrower: { id: "org_lab", kind: "organization" },
  expiresAt: "2030-03-31T14:59:59Z",
  id: "lending-lab",
  limits: { ...zero, cpuCores: 4 },
  status: "active",
  usage: zero,
};

interface Backend {
  organizations: Organization[];
  lendingBodies: unknown[];
  approveBodies: unknown[];
}

const handlers = (backend: Backend, lendingStatus: number): HttpHandler[] => [
  mockMe("owner"),
  mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } }),
  http.get(`${api}/admin/organizations`, () => HttpResponse.json({ items: backend.organizations })),
  mockApiJson("get", "/admin/lendings", ok, { body: { items: [] } }),
  mockApiJson("get", "/admin/github-installations", ok, { body: { items: [] } }),
  http.post(`${api}/admin/organizations/org_lab/approve`, async ({ request }) => {
    const body: unknown = await request.json();
    const approved: Organization = { ...application, status: "approved" };
    backend.approveBodies.push(body);
    backend.organizations = [approved];
    return HttpResponse.json(approved);
  }),
  http.post(`${api}/admin/lendings`, async ({ request }) => {
    backend.lendingBodies.push(await request.json());
    if (lendingStatus === created) {
      return HttpResponse.json(lending, { status: created });
    }
    return HttpResponse.json(
      { code: "lending.already_exists", detail: "exists", status: conflict, title: "Conflict" },
      { headers: { "Content-Type": "application/problem+json" }, status: lendingStatus },
    );
  }),
];

const approve = async (): Promise<void> => {
  renderConsole("/console/lender/organizations");
  const table = await screen.findByRole("table", { name: "組織の申請" });
  fireEvent.click(within(table).getByRole("button", { name: "承認を検討" }));
  fireEvent.change(screen.getByLabelText("期限"), { target: { value: "2030-03-31" } });
  fireEvent.click(screen.getByRole("button", { name: "承認" }));
};

describe("組織の画面（貸し手）のコンテナ", () => {
  it("承認と貸出の作成を順に送る", async () => {
    const backend: Backend = { approveBodies: [], lendingBodies: [], organizations: [application] };
    const server = listenConsole(...handlers(backend, created));
    try {
      await approve();
      await expect.poll(() => backend.lendingBodies.length).toBe(1);
      expect(backend.approveBodies).toStrictEqual([
        { googleAccounts: { mode: "invited_only" }, workspaceMembersCanCreateOrganizations: false },
      ]);
      expect(backend.lendingBodies[0]).toMatchObject({
        borrower: { id: "org_lab", kind: "organization" },
        expiresAt: "2030-03-31T14:59:59.000Z",
        limits: {
          cpuCores: 4,
          instanceCount: 4,
          memoryMiB: 8192,
          publicNameCount: 2,
          storageGiB: 100,
        },
      });
    } finally {
      server.close();
    }
  });

  it("貸出だけ失敗したら、承認済みで貸出のない組織として残し、付け直せる", async () => {
    const backend: Backend = { approveBodies: [], lendingBodies: [], organizations: [application] };
    const server = listenConsole(...handlers(backend, conflict));
    try {
      await approve();
      expect(
        await screen.findByText("ml-lab は承認しましたが、貸出を付けられませんでした"),
      ).toBeDefined();
      const table = await screen.findByRole("table", { name: "組織" });
      expect(await within(table).findByRole("button", { name: "貸出を付ける" })).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("期限を入れずに承認すると、API を呼ばずに理由を出す", async () => {
    const backend: Backend = { approveBodies: [], lendingBodies: [], organizations: [application] };
    const server = listenConsole(...handlers(backend, created));
    try {
      renderConsole("/console/lender/organizations");
      const table = await screen.findByRole("table", { name: "組織の申請" });
      fireEvent.click(within(table).getByRole("button", { name: "承認を検討" }));
      fireEvent.click(screen.getByRole("button", { name: "承認" }));
      expect(await screen.findByText("期限を YYYY-MM-DD の形で入力してください。")).toBeDefined();
      expect(backend.approveBodies).toStrictEqual([]);
    } finally {
      server.close();
    }
  });
});

describe("承認済み組織の操作", () => {
  it("貸出の付け直しが失敗しても入力を残す", async () => {
    const backend: Backend = {
      approveBodies: [],
      lendingBodies: [],
      organizations: [{ ...application, status: "approved" }],
    };
    const server = listenConsole(...handlers(backend, conflict));
    try {
      const panel = await attachLending();
      expect(await within(panel).findByText("この借り手にはすでに貸出があります。")).toBeDefined();
      expect(within(panel).getByLabelText("期限")).toHaveProperty("value", "2030-03-31");
      expect(backend.approveBodies).toStrictEqual([]);
    } finally {
      server.close();
    }
  });

  it("現在の Workspace 設定を表示し、変更を保存する", async () => {
    const { patched, server } = listenWorkspaceSettings();
    try {
      const domain = await openWorkspaceSettings();
      expect(domain).toHaveProperty("value", "lab.example.jp");
      changeWorkspaceDomain(domain);
      expect(await screen.findByText("ml-lab の参加設定を保存しました")).toBeDefined();
      expect(patched).toStrictEqual([
        {
          googleAccounts: { domain: "new.example.jp", mode: "workspace" },
        },
      ]);
    } finally {
      server.close();
    }
  });
  it("作成許可だけを変えた場合、古いドメインを送り直さない", async () => {
    const { patched, server } = listenWorkspaceSettings();
    try {
      await openWorkspaceSettings();
      fireEvent.click(screen.getByRole("radio", { name: "作れない" }));
      fireEvent.click(screen.getByRole("button", { name: "設定を保存" }));
      expect(await screen.findByText("ml-lab の参加設定を保存しました")).toBeDefined();
      expect(patched).toStrictEqual([{ workspaceMembersCanCreateOrganizations: false }]);
    } finally {
      server.close();
    }
  });
});

const openWorkspaceSettings = async (): Promise<HTMLElement> => {
  renderConsole("/console/lender/organizations");
  fireEvent.click(await screen.findByRole("button", { name: "参加設定を変える" }));
  return screen.getByRole("textbox", { name: "Workspace のドメイン" });
};

const changeWorkspaceDomain = (domain: HTMLElement): void => {
  fireEvent.change(domain, { target: { value: "new.example.jp" } });
  fireEvent.click(screen.getByRole("button", { name: "設定を保存" }));
};

const attachLending = async (): Promise<HTMLElement> => {
  renderConsole("/console/lender/organizations");
  const table = await screen.findByRole("table", { name: "組織" });
  fireEvent.click(within(table).getByRole("button", { name: "貸出を付ける" }));
  fireEvent.change(screen.getByLabelText("期限"), { target: { value: "2030-03-31" } });
  const panel = screen.getByRole("region", { name: "ml-lab に貸出を付ける" });
  fireEvent.click(within(panel).getByRole("button", { name: "貸出を付ける" }));
  return panel;
};

const listenWorkspaceSettings = (): {
  readonly patched: readonly unknown[];
  readonly server: ReturnType<typeof listenConsole>;
} => {
  const lab: Organization = {
    ...application,
    googleAccounts: { domain: "lab.example.jp", mode: "workspace" },
    status: "approved",
    workspaceMembersCanCreateOrganizations: true,
  };
  const backend: Backend = { approveBodies: [], lendingBodies: [], organizations: [lab] };
  const patched: unknown[] = [];
  const patchSettings = http.patch(`${api}/admin/organizations/org_lab`, async ({ request }) => {
    patched.push(await request.json());
    return HttpResponse.json(lab);
  });
  const server = listenConsole(...handlers(backend, created), patchSettings);
  return { patched, server };
};
