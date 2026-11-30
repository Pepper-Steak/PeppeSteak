import { expect, test as it } from "@playwright/test";
import { login, sameOriginHeaders } from "../fixtures/session.ts";

const status = { ok: 200, notFound: 404 } as const;

const originOf = (baseUrl: unknown): string => {
  if (typeof baseUrl !== "string") {
    throw new Error("Playwright baseURL must point to the temporary PeppeSteak process");
  }

  return new URL(baseUrl).origin;
};

// biome-ignore lint/security/noSecrets: the test title is Japanese prose, not a credential.
it("管理画面は /console/ と深いパスの直接アクセスで開ける", async ({ request }) => {
  const responses = await Promise.all(
    ["/console/", "/console/vms"].map((path) => request.get(path)),
  );
  const bodies = await Promise.all(responses.map((response) => response.text()));
  for (const response of responses) {
    expect(response.status()).toBe(status.ok);
    expect(response.headers()["content-type"]).toContain("text/html");
  }
  for (const body of bodies) {
    expect(body).toContain('<div id="root">');
  }
});

it("存在しない bundle は index.html で隠さず 404 にする", async ({ request }) => {
  const response = await request.get("/console/assets/does-not-exist.js");
  expect(response.status()).toBe(status.notFound);
  expect(response.headers()["content-type"]).not.toContain("text/html");
});

it("存在しない API パスは Problem の 404 を返す", async ({ request }, testInfo) => {
  const origin = originOf(testInfo.project.use.baseURL);
  const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);

  const response = await request.get("/api/v1/does-not-exist", { headers });
  expect(response.status()).toBe(status.notFound);
  expect(response.headers()["content-type"]).toContain("application/problem+json");
  expect(await response.json()).toMatchObject({ code: "route.not_found" });
});
