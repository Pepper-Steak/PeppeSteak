// biome-ignore lint/correctness/noUnresolvedImports: Playwright re-exports these types through its package declarations, which TypeScript resolves.
import { type APIRequestContext, type APIResponse, expect, test as it } from "@playwright/test";
import { login, sameOriginHeaders } from "../fixtures/session.ts";

const status = { ok: 200, created: 201, forbidden: 403, notFound: 404 } as const;
const dayInMilliseconds = 86_400_000;
const limits = {
  cpuCores: 2,
  memoryMiB: 2048,
  storageGiB: 20,
  instanceCount: 2,
  publicNameCount: 0,
} as const;

type Headers = Record<string, string>;

interface Sessions {
  owner: Headers;
  alice: Headers;
  bob: Headers;
}

const lendingRequest = (borrowerId: string): Record<string, unknown> => ({
  borrower: { kind: "user", id: borrowerId },
  expiresAt: new Date(Date.now() + dayInMilliseconds).toISOString(),
  limits,
});

const lendingOf = (
  client: APIRequestContext,
  headers: Headers,
  borrowerId: string,
): Promise<APIResponse> => client.get(`/api/v1/borrowers/${borrowerId}/lending`, { headers });

const expectProblem = async (
  response: APIResponse,
  expectedStatus: number,
  code: string,
): Promise<void> => {
  expect(response.status()).toBe(expectedStatus);
  expect(await response.json()).toMatchObject({ status: expectedStatus, code });
};

const expectBorrowers = async (client: APIRequestContext, sessions: Sessions): Promise<void> => {
  const profile = await client.get("/api/v1/me", { headers: sessions.alice });
  expect(profile.status()).toBe(status.ok);
  expect(await profile.json()).toMatchObject({
    id: "dev-alice",
    borrowers: [{ kind: "user", id: "dev-alice" }],
  });

  await expectProblem(
    await lendingOf(client, sessions.alice, "dev-alice"),
    status.notFound,
    "lending.not_found",
  );
};

const lend = async (client: APIRequestContext, sessions: Sessions): Promise<unknown> => {
  const refused = await client.post("/api/v1/admin/lendings", {
    headers: sessions.alice,
    data: lendingRequest("dev-alice"),
  });
  await expectProblem(refused, status.forbidden, "auth.owner_required");

  const created = await client.post("/api/v1/admin/lendings", {
    headers: sessions.owner,
    data: lendingRequest("dev-alice"),
  });
  expect(created.status()).toBe(status.created);

  const lending: unknown = await created.json();
  expect(lending).toMatchObject({
    borrower: { kind: "user", id: "dev-alice" },
    status: "active",
    limits,
  });

  return lending;
};

const expectBorrowerIsolation = async (
  client: APIRequestContext,
  sessions: Sessions,
  lending: unknown,
): Promise<void> => {
  const own = await lendingOf(client, sessions.alice, "dev-alice");
  expect(own.status()).toBe(status.ok);
  expect(await own.json()).toStrictEqual(lending);

  await expectProblem(
    await lendingOf(client, sessions.bob, "dev-alice"),
    status.notFound,
    "borrower.not_found",
  );
  await expectProblem(
    await lendingOf(client, sessions.owner, "dev-alice"),
    status.notFound,
    "borrower.not_found",
  );
  await expectProblem(
    await lendingOf(client, sessions.bob, "dev-bob"),
    status.notFound,
    "lending.not_found",
  );
};

const runLendingFlow = async (client: APIRequestContext, origin: string): Promise<unknown> => {
  const sessions: Sessions = {
    owner: sameOriginHeaders(await login(client, "dev-owner", origin), origin),
    alice: sameOriginHeaders(await login(client, "dev-alice", origin), origin),
    bob: sameOriginHeaders(await login(client, "dev-bob", origin), origin),
  };

  await expectBorrowers(client, sessions);
  const lending = await lend(client, sessions);
  await expectBorrowerIsolation(client, sessions, lending);

  return lending;
};

// biome-ignore lint/security/noSecrets: the test title is Japanese prose, not a credential.
it("借り手は自分が操作できる借り手の貸出だけを公開 API で見られる", async ({
  request,
}, testInfo) => {
  const baseUrl = testInfo.project.use.baseURL;
  if (typeof baseUrl !== "string") {
    throw new Error("Playwright baseURL must point to the temporary PeppeSteak process");
  }
  const { origin } = new URL(baseUrl);
  expect(await runLendingFlow(request, origin)).toMatchObject({
    borrower: { kind: "user", id: "dev-alice" },
  });
});
