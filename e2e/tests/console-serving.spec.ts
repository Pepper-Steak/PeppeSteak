import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = { ok: 200, notFound: 404 } as const;
// Vite の base（/console/）と配信パスの食い違いを、index.html が指す URL で検出する。
const scriptPattern = /<script\b[^>]*\bsrc="(?<url>\/console\/assets\/[^"]+\.js)"/gu;
const stylesheetPattern =
  /<link\b(?=[^>]*\brel="stylesheet")[^>]*\bhref="(?<url>\/console\/assets\/[^"]+\.css)"/gu;

const urlsOf = (html: string, pattern: RegExp): string[] =>
  [...html.matchAll(pattern)].map((match) => {
    const { url = "" } = match.groups ?? {};

    return url;
  });

// index.html が参照する JS と CSS の URL を、期待する Content-Type とともに返す。
const referencedBundles = (html: string): { url: string; type: string }[] => [
  ...urlsOf(html, scriptPattern).map((url) => ({ url, type: "text/javascript" })),
  ...urlsOf(html, stylesheetPattern).map((url) => ({ url, type: "text/css" })),
];

// biome-ignore lint/security/noSecrets: the test title is Japanese prose, not a credential.
it.describe("管理画面の配信", () => {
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

  // biome-ignore lint/security/noSecrets: the test title is Japanese prose, not a credential.
  it("index.html が参照する JS と CSS を Content-Type 付きで取得できる", async ({ request }) => {
    const html = await (await request.get("/console/")).text();
    const expectations = referencedBundles(html);
    expect(expectations.some(({ type }) => type === "text/javascript")).toBe(true);
    expect(expectations.some(({ type }) => type === "text/css")).toBe(true);

    const responses = await Promise.all(expectations.map(({ url }) => request.get(url)));
    for (const [index, response] of responses.entries()) {
      const { url, type } = expectations[index] ?? { url: "", type: "" };
      expect(response.status(), url).toBe(status.ok);
      expect(response.headers()["content-type"]?.startsWith(type), url).toBe(true);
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
});
