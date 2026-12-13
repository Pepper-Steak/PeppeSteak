import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import { listenConsole, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

import {
  baseReads,
  borrowerPath,
  endpoint,
  endpointApi,
  ownerApi,
  pagePath,
  register,
} from "./publicationOperationFixture.ts";

const unprocessable = 422;

describe("公開画面", () => {
  it("公開名の入力欄に API のエラーを表示する", async () => {
    const server = listenConsole(
      ...baseReads(),
      mockApiJson("get", `${borrowerPath}/endpoints`, ok, { body: { items: [] } }),
      mockApiJson("get", `${borrowerPath}/public-names`, ok, { body: { items: [] } }),
      mockApiJson("post", `${borrowerPath}/endpoints`, unprocessable, {
        body: {
          code: "publication.invalid_name",
          errors: [{ code: "publication.invalid_name", field: "publicName" }],
          status: unprocessable,
          title: "Invalid",
          type: "about:blank",
        },
      }),
    );
    try {
      renderConsole(pagePath);
      await register();
      await screen.findByText("公開名の形式を確認してください。");
      expect(screen.getByLabelText("公開名").getAttribute("aria-invalid")).toBe("true");
    } finally {
      server.close();
    }
  });

  it("一時停止中は登録と解除を無効にする", async () => {
    const server = listenConsole(
      ...baseReads("paused"),
      mockApiJson("get", `${borrowerPath}/endpoints`, ok, { body: { items: [endpoint] } }),
      mockApiJson("get", `${borrowerPath}/public-names`, ok, { body: { items: [] } }),
    );
    try {
      renderConsole(pagePath);
      const remove = await screen.findByRole("button", { name: "demo を解除" });
      expect(remove.hasAttribute("disabled")).toBe(true);
      expect(screen.getByRole("button", { name: "公開を登録" }).hasAttribute("disabled")).toBe(
        true,
      );
    } finally {
      server.close();
    }
  });
});

const staleStatus = 404;
const unauthorizedStatus = 401;
const forbiddenStatus = 403;
const existingEndpoint = (): HttpHandler =>
  mockApiJson("get", `${borrowerPath}/endpoints`, ok, { body: { items: [endpoint] } });
const noHeldNames = (): HttpHandler =>
  mockApiJson("get", `${borrowerPath}/public-names`, ok, { body: { items: [] } });
const clickRemove = async (): Promise<void> => {
  renderConsole(pagePath);
  fireEvent.click(await screen.findByRole("button", { name: "demo を解除" }));
};
const staleRemoval = (): readonly HttpHandler[] => {
  let hasDisappeared = false;
  return [
    http.get(`${ownerApi}/endpoints`, () => {
      if (hasDisappeared) {
        return HttpResponse.json({ items: [] });
      }
      return HttpResponse.json({ items: [endpoint] });
    }),
    http.delete(`${endpointApi}/${endpoint.id}`, () => {
      hasDisappeared = true;
      return HttpResponse.json(
        {
          code: "endpoint.not_found",
          status: staleStatus,
          title: "Not found",
          type: "about:blank",
        },
        { status: staleStatus },
      );
    }),
  ];
};

describe("公開操作のエラー", () => {
  it("解除 404 では移動せず一覧を再取得する", async () => {
    const server = listenConsole(...baseReads(), ...staleRemoval(), noHeldNames());
    try {
      await clickRemove();
      expect((await screen.findByRole("alert")).textContent).toContain("対象が見つかりません");
      expect(await screen.findByText("公開サービスはありません。")).toBeDefined();
      expect(screen.getByRole("heading", { level: 1, name: "Web で公開" })).toBeDefined();
      expect(screen.queryByRole("button", { name: "元に戻す" })).toBeNull();
    } finally {
      server.close();
    }
  });

  it("解除 403 では画面内に失敗を表示する", async () => {
    const server = listenConsole(
      ...baseReads(),
      existingEndpoint(),
      noHeldNames(),
      mockApiJson("delete", "/endpoints/{endpointId}", forbiddenStatus, {
        body: {
          code: "auth.owner_required",
          status: forbiddenStatus,
          title: "Forbidden",
          type: "about:blank",
        },
      }),
    );
    try {
      await clickRemove();
      expect((await screen.findByRole("alert")).textContent).toContain("権限がありません");
      expect(screen.getByRole("heading", { level: 1, name: "Web で公開" })).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("解除 401 では標準のログイン案内に移動する", async () => {
    const server = listenConsole(
      ...baseReads(),
      existingEndpoint(),
      noHeldNames(),
      mockApiJson("delete", "/endpoints/{endpointId}", unauthorizedStatus, {
        body: {
          code: "auth.unauthenticated",
          status: unauthorizedStatus,
          title: "Unauthorized",
          type: "about:blank",
        },
      }),
    );
    try {
      await clickRemove();
      expect(await screen.findByRole("heading", { name: "ログインが必要です" })).toBeDefined();
    } finally {
      server.close();
    }
  });
});
