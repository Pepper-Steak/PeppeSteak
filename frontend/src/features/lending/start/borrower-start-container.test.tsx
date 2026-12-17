import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok, personal } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const startRoute = "/console/borrower/start";
const instancesPath = "/borrowers/{borrowerId}/instances";
const stepHeading = "利用開始までの3ステップ";
const stepLabel = "利用開始までの手順";
const inviteNotice = "招待を受け入れました。";
const failureNotice = "利用開始の準備状況を取得できませんでした。";
const unavailable = 503;
const createdAt = "2026-12-01T00:00:00Z";
const key: components["schemas"]["SSHKey"] = {
  createdAt,
  fingerprint: "SHA256:fixture-fingerprint",
  id: "fixture-key",
  name: "fixture",
};
const instance: components["schemas"]["Instance"] = {
  borrower: { id: personal.id, kind: personal.kind },
  createdAt,
  desiredState: "running",
  id: "fixture-vm",
  keyLookupEnabled: true,
  lendingId: "fixture-lending",
  lifecycle: "ready",
  name: "fixture-vm",
  observedAt: createdAt,
  observedState: "running",
  sizeId: "small",
  templateId: "linux",
};

const itemsWith = <T,>(hasItem: boolean, item: T): T[] => {
  if (hasItem) {
    return [item];
  }
  return [];
};

const mockKeys = (hasKeys: boolean): HttpHandler =>
  mockApiJson("get", "/ssh-keys", ok, { body: { items: itemsWith(hasKeys, key) } });

const mockInstances = (hasInstance: boolean): HttpHandler =>
  mockApiJson("get", instancesPath, ok, { body: { items: itemsWith(hasInstance, instance) } });

const keyAction = { href: "/console/borrower/keys", label: "接続の鍵を登録" };
const vmAction = { href: "/console/borrower/vms/create", label: "VM を作成" };
const publishAction = { href: "/console/borrower/publications", label: "Web で公開" };
const actions = [keyAction, vmAction, publishAction] as const;
type Action = (typeof actions)[number];

const readAction = (action: Action): { href: string | null; variant: string | null } => {
  const link = within(screen.getByRole("main")).getByRole("link", {
    name: action.label,
  });
  return { href: link.getAttribute("href"), variant: link.getAttribute("data-variant") };
};

const expectedVariant = (isNext: boolean): "primary" | "secondary" => {
  if (isNext) {
    return "primary";
  }
  return "secondary";
};

const retryWithNoVm = async (server: ReturnType<typeof listenConsole>): Promise<void> => {
  const user = userEvent.setup();
  server.use(mockInstances(false));
  await user.click(screen.getByRole("button", { name: "再試行" }));
};

const readSteps = (): HTMLElement[] =>
  within(screen.getByRole("list", { name: stepLabel })).getAllByRole("listitem");

describe("はじめにの案内と進捗", () => {
  it.each([
    {
      hasKeys: false,
      hasInstance: false,
      nextAction: keyAction,
      states: ["now", "later", "later"],
    },
    { hasKeys: true, hasInstance: false, nextAction: vmAction, states: ["done", "now", "later"] },
    {
      hasKeys: true,
      hasInstance: true,
      nextAction: publishAction,
      states: ["done", "done", "now"],
    },
    { hasKeys: false, hasInstance: true, nextAction: keyAction, states: ["now", "done", "later"] },
  ])(
    "鍵=$hasKeys、VM=$hasInstance のとき $nextAction.label を案内する",
    async ({ hasKeys, hasInstance, nextAction, states }) => {
      const server = listenConsole(mockMe(), mockKeys(hasKeys), mockInstances(hasInstance));
      try {
        renderConsole(startRoute);
        await screen.findByRole("heading", { name: stepHeading });
        const steps = readSteps();
        expect(steps.map((step) => step.getAttribute("data-state"))).toStrictEqual(states);
        expect(steps.map((step) => step.getAttribute("aria-current") === "step")).toStrictEqual(
          states.map((state) => state === "now"),
        );
        expect(actions.map(readAction)).toStrictEqual(
          actions.map((action) => ({
            href: action.href,
            variant: expectedVariant(action === nextAction),
          })),
        );
      } finally {
        server.close();
      }
    },
  );
});

describe("はじめにへの入口", () => {
  it.each([
    { from: "invite", showNotice: true },
    { from: "login", showNotice: false },
  ])("$from からの案内を出し分ける", async ({ from, showNotice }) => {
    const server = listenConsole(mockMe(), mockKeys(false), mockInstances(false));
    try {
      renderConsole({ pathname: startRoute, state: { from } });
      await screen.findByRole("heading", { name: stepHeading });
      expect(within(screen.getByRole("main")).queryAllByText(inviteNotice)).toHaveLength(
        Number(showNotice),
      );
    } finally {
      server.close();
    }
  });
});

describe("はじめにの取得エラー", () => {
  it("一覧の取得に失敗しても再試行して案内を表示できる", async () => {
    const server = listenConsole(
      mockMe(),
      mockKeys(true),
      mockApiJson("get", instancesPath, unavailable, {
        body: {
          code: "test.unavailable",
          status: unavailable,
          title: "Unavailable",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(startRoute);
      expect((await screen.findByRole("alert")).textContent).toContain(failureNotice);
      await retryWithNoVm(server);

      await screen.findByRole("heading", { name: stepHeading });
      expect(screen.queryByText(failureNotice)).toBeNull();
      expect(readAction(vmAction).variant).toBe("primary");
    } finally {
      server.close();
    }
  });
});
