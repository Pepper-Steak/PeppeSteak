// biome-ignore-all lint/security/noSecrets: API 応答と日本語の画面表示にはテスト用の固定値だけを使う。
import { fireEvent, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const path = "/console/lender/hosts";
const resources = { cpuCores: 12, memoryMiB: 8192, storageGiB: 100 };
const host = {
  allocated: { cpuCores: 4, memoryMiB: 4096, storageGiB: 64 },
  capacity: resources,
  id: "node-1",
  name: "Host A",
  observedAt: "2026-12-01T00:00:00Z",
  status: "online",
} as const;
const tmpl: components["schemas"]["AdminTemplate"] = {
  createdAt: "2026-12-01T00:00:00Z",
  enabled: true,
  id: "template-1",
  name: "Template A",
  sources: [{ computeHostId: host.id, vmid: 111 }],
};
const unauthorized = 401;
const conflict = 409;
const invalid = 422;
const created = 201;
const notFound = 404;
const capacityHint = /0 以上の整数/u;
const vmidHint = /100 以上の整数/u;
const unavailableCapacity = "貸出容量を割当済みの使用量より小さくすることはできません。";
const unavailableTemplate = "指定した VMID のテンプレートが提供ホストにありません。";
const updated = "変更を保存しました。";

const actions = mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } });
const hosts = mockApiJson("get", "/admin/compute-hosts", ok, { body: { items: [host] } });
const templates = mockApiJson("get", "/admin/templates", ok, { body: { items: [tmpl] } });
const inputTemplate = async (): Promise<void> => {
  const name = await screen.findByLabelText("テンプレート名");
  fireEvent.change(name, { target: { value: "Example" } });
  fireEvent.change(screen.getByLabelText("Host Aの VMID"), { target: { value: "204" } });
  fireEvent.click(screen.getByRole("button", { name: "テンプレートを追加" }));
};

type Server = ReturnType<typeof listenConsole>;
const withServer = async <T,>(run: (server: Server) => Promise<T>): Promise<T> => {
  const server = listenConsole(mockMe("owner"), actions, hosts, templates);
  try {
    return await run(server);
  } finally {
    server.close();
  }
};
const changeCapacity = (cpu: HTMLElement, value: string): void => {
  fireEvent.change(cpu, { target: { value } });
  fireEvent.click(screen.getByRole("button", { name: "貸出容量を保存" }));
};

const rejectCapacity = async (server: Server): Promise<readonly [HTMLElement, HTMLElement]> => {
  server.use(
    mockApiJson("patch", "/admin/compute-hosts/{computeHostId}", conflict, {
      body: {
        code: "compute_host.capacity_below_allocated",
        status: conflict,
        title: "Conflict",
        type: "about:blank",
      },
    }),
  );
  renderConsole(path);
  const cpu = await screen.findByLabelText("CPU（コア）");
  changeCapacity(cpu, "2");
  const alert = await screen.findByText(unavailableCapacity);
  server.use(mockApiJson("patch", "/admin/compute-hosts/{computeHostId}", ok, { body: host }));
  changeCapacity(cpu, "12");
  return [alert, await screen.findByText(updated)];
};

const finishTemplate = async (): Promise<readonly [HTMLElement, HTMLElement]> => {
  await inputTemplate();
  const saved = await screen.findByText(updated);
  fireEvent.click(screen.getByRole("button", { name: "Template A：無効にする" }));
  fireEvent.click(screen.getByRole("button", { name: "無効にする" }));
  return [saved, await screen.findByRole("button", { name: "Template A：有効にする" })];
};

const registerTemplate = async (
  server: Server,
): Promise<readonly [HTMLElement, HTMLElement, HTMLElement]> => {
  server.use(
    mockApiJson("post", "/admin/templates", invalid, {
      body: {
        code: "template.source_not_found",
        status: invalid,
        title: "Unprocessable Content",
        type: "about:blank",
      },
    }),
  );
  renderConsole(path);
  await inputTemplate();
  const alert = await screen.findByText(unavailableTemplate);
  server.use(
    mockApiJson("post", "/admin/templates", created, { body: tmpl }),
    mockApiJson("patch", "/admin/templates/{templateId}", ok, {
      body: { ...tmpl, enabled: false },
      inspect: () => {
        server.use(
          mockApiJson("get", "/admin/templates", ok, {
            body: { items: [{ ...tmpl, enabled: false }] },
          }),
        );
      },
    }),
  );

  return [alert, ...(await finishTemplate())];
};

describe("提供ホストの管理", () => {
  it("提供ホストを表示し保守中にする", async () => {
    const server = listenConsole(mockMe("owner"), actions, hosts, templates);
    try {
      server.use(
        mockApiJson("patch", "/admin/compute-hosts/{computeHostId}", ok, {
          body: { ...host, status: "maintenance" },
          inspect: () => {
            server.use(
              mockApiJson("get", "/admin/compute-hosts", ok, {
                body: { items: [{ ...host, status: "maintenance" }] },
              }),
            );
          },
        }),
      );
      renderConsole(path);
      expect(await screen.findByText("正常", { exact: true })).toBeDefined();
      fireEvent.click(await screen.findByRole("button", { name: "Host A：保守中にする" }));
      expect(await screen.findByRole("button", { name: "Host A：保守を解除" })).toBeDefined();
      expect(screen.getByRole("meter", { name: "CPU" }).getAttribute("aria-valuetext")).toBe(
        "4 / 12 コア",
      );
      expect(screen.getByRole("meter", { name: "メモリ" }).getAttribute("aria-valuetext")).toBe(
        "4 / 8 GiB",
      );
    } finally {
      server.close();
    }
  });
  it("容量の競合を案内し、修正して保存できる", async () => {
    const [alert, saved] = await withServer(rejectCapacity);
    expect(alert.textContent).toContain(unavailableCapacity);
    expect(saved.textContent).toContain(updated);
  });
  it("テンプレートの登録エラーを案内し、やり直して無効化できる", async () => {
    const [alert, saved, enable] = await withServer(registerTemplate);
    expect(alert.textContent).toContain(unavailableTemplate);
    expect(saved.textContent).toContain(updated);
    expect(enable.textContent).toContain("有効にする");
  });
});

describe("提供ホストの認証エラー", () => {
  it.each(["/admin/compute-hosts", "/admin/templates"] as const)(
    "%s の取得で 401 が返るとログインを案内する",
    async (target) => {
      const server = listenConsole(mockMe("owner"), actions, hosts, templates);
      try {
        const api = target;
        server.use(
          mockApiJson("get", api, unauthorized, {
            body: {
              code: "auth.unauthenticated",
              status: unauthorized,
              title: "Unauthorized",
              type: "about:blank",
            },
          }),
        );
        renderConsole(path);
        expect(await screen.findByRole("heading", { name: "ログインが必要です" })).toBeDefined();
      } finally {
        server.close();
      }
    },
  );
  it("保存で 401 が返るとログインを案内する", async () => {
    const server = listenConsole(mockMe("owner"), actions, hosts, templates);
    try {
      server.use(
        mockApiJson("patch", "/admin/compute-hosts/{computeHostId}", unauthorized, {
          body: {
            code: "auth.unauthenticated",
            status: unauthorized,
            title: "Unauthorized",
            type: "about:blank",
          },
        }),
      );
      renderConsole(path);
      changeCapacity(await screen.findByLabelText("CPU（コア）"), "10");
      expect(await screen.findByRole("heading", { name: "ログインが必要です" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});

const submitTemplate = async (name: string, vmid: string): Promise<HTMLElement> => {
  renderConsole(path);
  fireEvent.change(await screen.findByLabelText("テンプレート名"), { target: { value: name } });
  fireEvent.change(screen.getByLabelText("Host Aの VMID"), { target: { value: vmid } });
  fireEvent.click(screen.getByRole("button", { name: "テンプレートを追加" }));
  return screen.findByText(vmidHint);
};

describe("提供ホストの入力の検査", () => {
  it.each(["-1", "1.5", ""])("容量に %j を入れると送信しない", async (value) => {
    const sent = vi.fn();
    const server = listenConsole(mockMe("owner"), actions, hosts, templates);
    try {
      server.use(
        mockApiJson("patch", "/admin/compute-hosts/{computeHostId}", ok, {
          body: host,
          inspect: sent,
        }),
      );
      renderConsole(path);
      changeCapacity(await screen.findByLabelText("CPU（コア）"), value);
      expect(await screen.findByText(capacityHint)).toBeDefined();
      expect(sent).not.toHaveBeenCalled();
    } finally {
      server.close();
    }
  });

  it.each([
    ["Example", ""],
    ["Example", "0"],
    ["Example", "99"],
    ["", "204"],
  ])("テンプレート名 %j・VMID %j では送信しない", async (name, vmid) => {
    const sent = vi.fn();
    const server = listenConsole(mockMe("owner"), actions, hosts, templates);
    try {
      server.use(mockApiJson("post", "/admin/templates", created, { body: tmpl, inspect: sent }));
      expect(await submitTemplate(name, vmid)).toBeDefined();
      expect(sent).not.toHaveBeenCalled();
    } finally {
      server.close();
    }
  });
});

const problemBody = (code: string, status: number): components["schemas"]["Problem"] => ({
  code,
  status,
  title: "Problem",
  type: "about:blank",
});

describe("提供ホストの操作の失敗", () => {
  it("保守の切り替えで 404 が返るとホストが見つからないと案内する", async () => {
    const server = listenConsole(mockMe("owner"), actions, hosts, templates);
    try {
      server.use(
        mockApiJson("patch", "/admin/compute-hosts/{computeHostId}", notFound, {
          body: problemBody("compute_host.not_found", notFound),
        }),
      );
      renderConsole(path);
      fireEvent.click(await screen.findByRole("button", { name: "Host A：保守中にする" }));
      expect(await screen.findByText("提供ホストが見つかりません。")).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("有効・無効の切り替えで 404 が返るとテンプレートが見つからないと案内する", async () => {
    const server = listenConsole(mockMe("owner"), actions, hosts, templates);
    try {
      server.use(
        mockApiJson("patch", "/admin/templates/{templateId}", notFound, {
          body: problemBody("template.not_found", notFound),
        }),
      );
      renderConsole(path);
      fireEvent.click(await screen.findByRole("button", { name: "Template A：無効にする" }));
      fireEvent.click(screen.getByRole("button", { name: "無効にする" }));
      expect(await screen.findByText("テンプレートが見つかりません。")).toBeDefined();
    } finally {
      server.close();
    }
  });
});
