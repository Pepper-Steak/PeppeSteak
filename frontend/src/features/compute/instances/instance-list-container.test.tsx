import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import {
  listenConsole,
  mockMe,
  ok,
  personal,
  personalLending,
} from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const vmRoute = "/console/borrower/vms";
const instancesPath = "/borrowers/{borrowerId}/instances";
const lendingPath = "/borrowers/{borrowerId}/lending";
const unavailable = 503;
const emptyNotice = "VM はまだありません。";
const instance: components["schemas"]["Instance"] = {
  borrower: { id: personal.id, kind: personal.kind },
  createdAt: "2026-12-01T00:00:00Z",
  desiredState: "stopped",
  id: "fixture-vm",
  keyLookupEnabled: true,
  lendingId: personalLending.id,
  lifecycle: "ready",
  name: "演習用 VM",
  observedAt: "2026-12-01T00:00:00Z",
  observedState: "stopped",
  sizeId: "small",
  templateId: "linux",
};

const mockInstances = (items: components["schemas"]["Instance"][]): HttpHandler =>
  mockApiJson("get", instancesPath, ok, { body: { items } });

const mockLending = (instanceCount: number): HttpHandler =>
  mockApiJson("get", lendingPath, ok, {
    body: { ...personalLending, usage: { ...personalLending.usage, instanceCount } },
  });

type ReadPath = typeof instancesPath | typeof lendingPath;

const mockUnavailable = (path: ReadPath): HttpHandler =>
  mockApiJson("get", path, unavailable, {
    body: {
      code: "test.unavailable",
      status: unavailable,
      title: "Unavailable",
      type: "about:blank",
    },
  });

const retryWithEmptyList = async (server: ReturnType<typeof listenConsole>): Promise<void> => {
  server.use(mockInstances([]), mockLending(0));
  await userEvent.setup().click(screen.getByRole("button", { name: "再試行" }));
};

describe("借り手のVM一覧のAPI連携", () => {
  it("取得したVMの詳細リンクと貸出上限を表示する", async () => {
    const server = listenConsole(mockMe(), mockInstances([instance]), mockLending(1));
    try {
      renderConsole(vmRoute);
      const link = await screen.findByRole("link", { name: instance.name });
      expect(link.getAttribute("href")).toBe(`${vmRoute}/${instance.id}`);
      expect(screen.getByRole("meter", { name: "VM" }).getAttribute("aria-valuetext")).toBe(
        "1 / 2 台",
      );
    } finally {
      server.close();
    }
  });

  it("正常応答が0件なら空の一覧を出し、上限は表示する", async () => {
    const server = listenConsole(mockMe(), mockInstances([]), mockLending(0));
    try {
      renderConsole(vmRoute);
      expect(await screen.findByText(emptyNotice)).toBeDefined();
      expect(screen.getByRole("meter", { name: "VM" }).getAttribute("aria-valuetext")).toBe(
        "0 / 2 台",
      );
    } finally {
      server.close();
    }
  });

  it.each([
    { path: instancesPath, message: "VM の一覧を取得できませんでした。" },
    { path: lendingPath, message: "貸出の上限を取得できませんでした。" },
  ] as const)("$message と表示し、再試行で一覧に戻る", async ({ path, message }) => {
    const server = listenConsole(
      mockMe(),
      mockUnavailable(path),
      mockInstances([]),
      mockLending(0),
    );
    try {
      renderConsole(vmRoute);
      expect((await screen.findByRole("alert")).textContent).toContain(message);
      await retryWithEmptyList(server);
      expect(await screen.findByText(emptyNotice)).toBeDefined();
      expect(screen.queryByText(message)).toBeNull();
    } finally {
      server.close();
    }
  });
});
