import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = { unauthorized: 401, notFound: 404 } as const;
const listPath = "/api/v1/borrowers/dev-bob/endpoints";

it.describe("published service queries", () => {
  for (const path of [listPath, "/api/v1/endpoints/example"]) {
    it(`requires login for GET ${path}`, async ({ request }) => {
      const response = await request.get(path);
      expect(response.status()).toBe(status.unauthorized);
      expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
    });
  }

  it("hides another borrower's published service list", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);
    const response = await request.get(listPath, { headers });
    expect(response.status()).toBe(status.notFound);
    expect(await response.json()).toMatchObject({ code: "borrower.not_found" });
  });
});
