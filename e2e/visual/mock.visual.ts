// biome-ignore-all lint/security/noSecrets: 日本語のテスト名。
import { expect, test as it } from "@playwright/test";
import { hasScenarioCoverage } from "./coverage.ts";
import { mockApi } from "./openapi-mock.ts";

const accepted = 202;
it.describe("api モック", () => {
  it("共通 API だけでは対象画面を撮影済みにしない", () => {
    const scenario = {
      screen: "借り手/Web で公開",
      path: "borrower/publications",
      role: "borrower" as const,
      states: { list: "normal" },
      overrides: { getMe: {} },
      expectedOperations: ["listEndpoints", "listPublicNames"],
    };
    expect(hasScenarioCoverage(scenario, new Set(["getMe"]))).toBe(false);
    expect(
      hasScenarioCoverage(scenario, new Set(["getMe", "listEndpoints", "listPublicNames"])),
    ).toBe(true);
  });
  it("共通レスポンス参照から受付済み Operation を返す", async ({ page }) => {
    await mockApi(page, {});
    await page.goto("/console/intro");
    const response = await page.evaluate(async () => {
      const result = await fetch("/api/v1/admin/lendings/lending-1/terminate", { method: "POST" });
      return {
        status: result.status,
        location: result.headers.get("location"),
        body: await result.json(),
      };
    });
    expect(response.status).toBe(accepted);
    expect(response.body).toMatchObject({ id: expect.any(String), steps: expect.any(Array) });
    expect(response.location).toBe(`/api/v1/operations/${encodeURIComponent(response.body.id)}`);
  });
});
