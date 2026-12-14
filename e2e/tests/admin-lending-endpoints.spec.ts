import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = { unauthorized: 401, forbidden: 403, notImplemented: 501 } as const;
const path = "/api/v1/admin/lendings/test-lending/endpoints";

it.describe("admin lending published service list", () => {
  it("requires login", async ({ request }) => {
    const response = await request.get(path);
    expect(response.status()).toBe(status.unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  it("requires the lender role before reading the inventory", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);
    const response = await request.get(path, { headers });
    expect(response.status()).toBe(status.forbidden);
    expect(await response.json()).toMatchObject({ code: "auth.owner_required" });
  });

  // 貸出別の読み取り先は #211 で接続する。
  it("reports unwired storage to the lender", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-owner", origin), origin);
    const response = await request.get(path, { headers });
    expect(response.status()).toBe(status.notImplemented);
    expect(await response.json()).toMatchObject({ code: "api.not_implemented" });
  });
});
