import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = { unauthorized: 401, notFound: 404 } as const;
const path = "/api/v1/borrowers/dev-bob/public-names";

it.describe("public name inventory", () => {
  it("requires a session", async ({ request }) => {
    const response = await request.get(path);
    expect(response.status()).toBe(status.unauthorized);
    expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
  });

  it("hides another borrower's public names", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);
    const response = await request.get(path, { headers });
    expect(response.status()).toBe(status.notFound);
    expect(await response.json()).toMatchObject({ code: "borrower.not_found" });
  });
});
