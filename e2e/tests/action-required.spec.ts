import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const path = "/api/v1/admin/action-required";
const status = { unauthorized: 401, forbidden: 403, notImplemented: 501 } as const;

it.describe("lender action required API", () => {
  it("requires authentication", async ({ request }) => {
    const response = await request.get(path);
    expect(response.status()).toBe(status.unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  for (const scenario of [
    { user: "dev-alice", status: status.forbidden, code: "auth.owner_required" },
    { user: "dev-owner", status: status.notImplemented, code: "api.not_implemented" },
  ]) {
    it(`returns ${scenario.status} for ${scenario.user}`, async ({ request }, testInfo) => {
      const origin = originOf(testInfo.project.use.baseURL);
      const session = await login(request, scenario.user, origin);
      const response = await request.get(path, { headers: sameOriginHeaders(session, origin) });
      expect(response.status()).toBe(scenario.status);
      expect(await response.json()).toMatchObject({ code: scenario.code });
    });
  }
});
