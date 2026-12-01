import { type APIRequestContext, expect } from "@playwright/test";

const noContent = 204;

/** Playwright の baseURL（一時プロセスのアドレス）からオリジンを得る。 */
export const originOf = (baseUrl: unknown): string => {
  if (typeof baseUrl !== "string") {
    throw new Error("Playwright baseURL must point to the temporary PeppeSteak process");
  }

  return new URL(baseUrl).origin;
};

/** 開発ログインで利用者のセッション cookie を得る。 */
export const login = async (
  client: APIRequestContext,
  userId: string,
  origin: string,
): Promise<string> => {
  const response = await client.post(`/dev/login/${userId}`, {
    headers: { origin, "sec-fetch-site": "same-origin" },
  });
  expect(response.status()).toBe(noContent);

  const cookie = response.headers()["set-cookie"]?.split(";")[0];
  if (cookie === undefined || !cookie.startsWith("__Host-session=")) {
    throw new Error("development login did not return a session cookie");
  }

  return cookie;
};

/** 管理 UI と同じオリジンからの要求として扱われるヘッダーを作る。 */
export const sameOriginHeaders = (session: string, origin: string): Record<string, string> => ({
  cookie: session,
  origin,
  "sec-fetch-site": "same-origin",
});
