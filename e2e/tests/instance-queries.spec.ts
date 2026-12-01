import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const unauthorized = 401;
const notFound = 404;
const paths = [
  "/borrowers/dev-alice/instances",
  "/instances/test-vm",
  "/instances/test-vm/connection",
] as const;

it.describe("borrower VM queries", () => {
  for (const path of paths) {
    it(`requires login for GET ${path}`, async ({ request }) => {
      const response = await request.get(`/api/v1${path}`);
      expect(response.status()).toBe(unauthorized);
      expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
    });
  }

  it("hides another borrower's VM list after login", async ({ request }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const headers = sameOriginHeaders(await login(request, "dev-alice", origin), origin);
    const response = await request.get("/api/v1/borrowers/dev-bob/instances", { headers });
    expect(response.status()).toBe(notFound);
    expect(await response.json()).toMatchObject({ code: "borrower.not_found" });
  });
});
