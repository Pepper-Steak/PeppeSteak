import { expect, test as it } from "@playwright/test";

const unauthorized = 401;
const requests = [
  ["POST", "/borrowers/dev-alice/instances"],
  ["POST", "/instances/test-vm/start"],
  ["POST", "/instances/test-vm/stop"],
  ["DELETE", "/instances/test-vm"],
  ["PATCH", "/instances/test-vm"],
] as const;

it.describe("instance mutations", () => {
  for (const [method, path] of requests) {
    it(`requires login for ${method} ${path}`, async ({ request }) => {
      const response = await request.fetch(`/api/v1${path}`, { method });
      expect(response.status()).toBe(unauthorized);
      expect(await response.json()).toMatchObject({ code: "auth.unauthenticated" });
    });
  }
});
