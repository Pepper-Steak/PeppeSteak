import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it, type Mock, vi } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { activeRefetchIntervalMs } from "../../../lib/refetchWhile.ts";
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

const mockInstances = (
  items: components["schemas"]["Instance"][],
  inspect: () => void = (): void => undefined,
): HttpHandler => mockApiJson("get", instancesPath, ok, { body: { items }, inspect });

const mockLending = (
  instanceCount: number,
  status: components["schemas"]["LendingStatus"] = "active",
): HttpHandler =>
  mockApiJson("get", lendingPath, ok, {
    body: { ...personalLending, status, usage: { ...personalLending.usage, instanceCount } },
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

const creating: components["schemas"]["Instance"] = {
  ...instance,
  activeOperationId: "operation-vm",
  lifecycle: "creating",
};

const advanceRefetchInterval = async (): Promise<void> => {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(activeRefetchIntervalMs);
  });
};

const loadSettledInstance = async (
  server: ReturnType<typeof listenConsole>,
  inspect: () => void,
): Promise<HTMLElement> => {
  server.use(mockInstances([instance], inspect));
  await advanceRefetchInterval();
  return screen.findByText("利用可能");
};

const startPollingScenario = (): {
  readonly inspect: Mock<() => void>;
  readonly server: ReturnType<typeof listenConsole>;
} => {
  vi.useFakeTimers({ toFake: ["setInterval", "clearInterval"] });
  const inspect = vi.fn<() => void>();
  const server = listenConsole(mockMe(), mockInstances([creating], inspect), mockLending(1));
  return { inspect, server };
};

describe("借り手のVM一覧の処理中と貸出状態", () => {
  it("処理中は一覧を自動取得し、処理完了後は自動取得を止める", async () => {
    const { inspect, server } = startPollingScenario();
    try {
      renderConsole(vmRoute);
      expect(await screen.findByText("作成中")).toBeDefined();
      expect(await loadSettledInstance(server, inspect)).toBeDefined();
      await advanceRefetchInterval();
      expect(inspect).toHaveBeenCalledTimes(2);
    } finally {
      server.close();
      vi.useRealTimers();
    }
  });

  it("貸出が一時停止中ならVMを作成できない旨を表示する", async () => {
    const server = listenConsole(mockMe(), mockInstances([instance]), mockLending(1, "paused"));
    try {
      renderConsole(vmRoute);
      expect(await screen.findByText("貸出は一時停止中です。VM を作成できません。")).toBeDefined();
    } finally {
      server.close();
    }
  });
});
