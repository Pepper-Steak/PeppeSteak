// biome-ignore-all lint/security/noSecrets: 合成の応答と日本語のテスト名を使う。
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { listenConsole, mockMe, mockSshKeys, ok } from "./consoleFixtures.ts";
import { mockApiJson } from "./mockApi.ts";
import { renderConsole } from "./renderApiContainer.tsx";

const notFound = 404;
const lending = "/borrowers/{borrowerId}/lending";
const instances = "/borrowers/{borrowerId}/instances";
const operations = "/borrowers/{borrowerId}/operations";
const endpoints = "/borrowers/{borrowerId}/endpoints";

describe("読み込みエラーの画面遷移", () => {
  it.each([
    ["", lending],
    ["/start", instances],
    ["/vms", instances],
    ["/vms/create", "/catalog/templates"],
    ["/vms/vm-1", "/instances/{instanceId}"],
    ["/operations", operations],
  ] as const)("借り手の画面 %s は 404 をエラー画面へ送る", async (path, resource) => {
    const server = listenConsole(
      mockMe(),
      mockApiJson("get", resource, notFound, {
        body: {
          code: "request.missing",
          status: notFound,
          title: "Not found",
          type: "about:blank",
        },
      }),
      mockSshKeys(),
      mockApiJson("get", lending, notFound, {
        body: {
          code: "lending.not_found",
          status: notFound,
          title: "Not found",
          type: "about:blank",
        },
      }),
      mockApiJson("get", instances, ok, { body: { items: [] } }),
      mockApiJson("get", operations, ok, { body: { items: [] } }),
      mockApiJson("get", endpoints, ok, { body: { items: [] } }),
      mockApiJson("get", "/catalog/sizes", ok, { body: { items: [] } }),
    );
    try {
      const view = renderConsole(`/console/borrower${path}`);
      expect(await screen.findByRole("heading", { name: "ページが見つかりません" })).toBeDefined();
      view.unmount();
    } finally {
      server.close();
    }
  });
});
