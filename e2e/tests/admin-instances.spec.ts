import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const unauthorized = 401;
const notImplemented = 501;
const deleteHeaders = { "idempotency-key": "e2e-admin-delete-1" };

it.describe("admin instance list and deletion", () => {
  it("requires login for the list", async ({ request }) => {
    const response = await request.get("/api/v1/admin/lendings/test-lending/instances");
    expect(response.status()).toBe(unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  it("requires login for deletion", async ({ request }) => {
    const response = await request.delete("/api/v1/admin/instances/test-vm", {
      headers: deleteHeaders,
    });
    expect(response.status()).toBe(unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  // VM の保存先は #10 でつなぐ。それまでは貸し手の要求にも 501 を返す。
  it("answers 501 while storage is unwired", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const owner = sameOriginHeaders(await login(request, "dev-owner", origin), origin);

    const list = await request.get("/api/v1/admin/lendings/test-lending/instances", {
      headers: owner,
    });
    expect(list.status()).toBe(notImplemented);
    expect(await list.json()).toMatchObject({ code: "api.not_implemented" });

    const removal = await request.delete("/api/v1/admin/instances/test-vm", {
      headers: { ...owner, ...deleteHeaders },
    });
    expect(removal.status()).toBe(notImplemented);
    expect(await removal.json()).toMatchObject({ code: "api.not_implemented" });
  });
});
