import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const unauthorized = 401;
const forbidden = 403;
const notImplemented = 501;
const path = "/api/v1/admin/operations";

it.describe("lender operation list", () => {
  it("requires login", async ({ request }) => {
    const response = await request.get(path);
    expect(response.status()).toBe(unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  it("refuses a borrower", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const borrower = sameOriginHeaders(await login(request, "dev-alice", origin), origin);

    const response = await request.get(path, { headers: borrower });
    expect(response.status()).toBe(forbidden);
    expect(await response.json()).toMatchObject({ code: "auth.owner_required" });
  });

  // 共有の Operation 保存先は #10 でつなぐ。それまでは貸し手の要求にも 501 を返す。
  it("answers 501 to the lender while the store is unwired", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const owner = sameOriginHeaders(await login(request, "dev-owner", origin), origin);

    const response = await request.get(`${path}?status=pending&kind=terminate_lending`, {
      headers: owner,
    });
    expect(response.status()).toBe(notImplemented);
    expect(await response.json()).toMatchObject({ code: "api.not_implemented" });
  });
});
