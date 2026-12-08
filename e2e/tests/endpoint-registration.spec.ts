import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = { unauthorized: 401, notFound: 404, notImplemented: 501 } as const;
const path = "/api/v1/borrowers/dev-alice/endpoints";
const registration = { publicName: "demo", instanceId: "sample-vm", port: 8080 };
const idempotencyKey = { "Idempotency-Key": "e2e-registration" };

it.describe("web publication registration", () => {
  it("requires an authenticated session", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const response = await request.post(path, {
      data: registration,
      headers: { ...idempotencyKey, origin, "sec-fetch-site": "same-origin" },
    });
    expect(response.status()).toBe(status.unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  it("rejects another borrower and reports missing storage for the caller's own borrower", async ({
    request,
  }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const session = await login(request, "dev-bob", origin);
    const headers = { ...sameOriginHeaders(session, origin), ...idempotencyKey };
    const denied = await request.post(path, { data: registration, headers });
    expect(denied.status()).toBe(status.notFound);
    expect(await denied.json()).toMatchObject({ code: "borrower.not_found" });

    const own = await request.post("/api/v1/borrowers/dev-bob/endpoints", {
      data: registration,
      headers,
    });
    expect(own.status()).toBe(status.notImplemented);
    expect(await own.json()).toMatchObject({ code: "api.not_implemented" });
  });
});

it.describe("web publication removal", () => {
  it("requires authentication and reports missing storage", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const endpoint = "/api/v1/endpoints/sample-endpoint";
    const key = { "Idempotency-Key": "e2e-removal" };
    const denied = await request.delete(endpoint, {
      headers: { ...key, origin, "sec-fetch-site": "same-origin" },
    });
    expect(denied.status()).toBe(status.unauthorized);
    expect(await denied.json()).toMatchObject({ code: "auth.unauthenticated" });

    const session = await login(request, "dev-alice", origin);
    const response = await request.delete(endpoint, {
      headers: { ...sameOriginHeaders(session, origin), ...key },
    });
    expect(response.status()).toBe(status.notImplemented);
    expect(await response.json()).toMatchObject({ code: "api.not_implemented" });
  });
});
