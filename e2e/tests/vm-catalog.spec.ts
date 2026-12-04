import { expect, test as it } from "@playwright/test";
import { login, sameOriginHeaders } from "../fixtures/session.ts";

const ok = 200;
const unauthorized = 401;

it.describe("カタログ", () => {
  for (const catalog of ["templates", "sizes"]) {
    const path = `/api/v1/catalog/${catalog}`;
    it(`requires a session for the ${catalog} catalog`, async ({ request }) => {
      const anonymous = await request.get(path);
      expect(anonymous.status()).toBe(unauthorized);
      expect(await anonymous.json()).toMatchObject({ code: "auth.unauthenticated" });
    });

    it(`reads the ${catalog} catalog after login`, async ({ request, baseURL }) => {
      if (baseURL === undefined) {
        throw new Error("The catalog test requires the temporary backend URL");
      }
      const { origin } = new URL(baseURL);
      const headers = sameOriginHeaders(await login(request, "dev-bob", origin), origin);
      const response = await request.get(path, { headers });
      expect(response.status()).toBe(ok);
      expect(await response.json()).toStrictEqual({ items: [] });
    });
  }
});
