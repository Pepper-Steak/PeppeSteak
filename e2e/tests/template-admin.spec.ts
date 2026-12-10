import { type APIRequestContext, type APIResponse, expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = {
  ok: 200,
  unauthorized: 401,
  forbidden: 403,
  notImplemented: 501,
} as const;
const path = "/api/v1/admin/templates";
const registration = {
  name: "Ubuntu",
  sources: [{ computeHostId: "host-a", vmid: 100 }],
};

interface Call {
  method: "GET" | "POST" | "PATCH";
  url: string;
  data: Record<string, unknown> | undefined;
}

const calls: readonly Call[] = [
  { method: "GET", url: path, data: undefined },
  { method: "POST", url: path, data: registration },
  { method: "PATCH", url: `${path}/missing`, data: { enabled: false } },
];

const send = (
  client: APIRequestContext,
  call: Call,
  headers: Record<string, string>,
): Promise<APIResponse> => {
  if (call.data === undefined) {
    return client.fetch(call.url, { method: call.method, headers });
  }
  return client.fetch(call.url, { method: call.method, headers, data: call.data });
};

// 登録簿の保存と Proxmox の読み取りは #10 で接続する。接続前は貸し手の認可だけが働き、501 を返す。
it.describe("テンプレート管理 API", () => {
  for (const call of calls) {
    const label = `${call.method} ${call.url}`;

    it(`requires login for ${label}`, async ({ request }) => {
      const response = await send(request, call, {});
      expect(response.status()).toBe(status.unauthorized);
      expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
    });

    it(`refuses a borrower for ${label}`, async ({ request }, testInfo) => {
      const origin = originOf(testInfo.project.use.baseURL);
      const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);
      const response = await send(request, call, headers);
      expect(response.status()).toBe(status.forbidden);
      expect(await response.json()).toMatchObject({ code: "auth.owner_required" });
    });

    it(`answers 501 to the owner for ${label} until the registry is connected`, async ({
      request,
    }, testInfo) => {
      const origin = originOf(testInfo.project.use.baseURL);
      const headers = sameOriginHeaders(await login(request, "dev-owner", origin), origin);
      const response = await send(request, call, headers);
      expect(response.status()).toBe(status.notImplemented);
      expect(await response.json()).toMatchObject({ code: "api.not_implemented" });
    });
  }

  it("keeps the public catalog readable while the registry is not connected", async ({
    request,
  }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);
    const response = await request.get("/api/v1/catalog/templates", { headers });
    expect(response.status()).toBe(status.ok);
    expect(await response.json()).toStrictEqual({ items: [] });
  });
});
