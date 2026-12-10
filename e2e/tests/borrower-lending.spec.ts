import { type APIRequestContext, type APIResponse, expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const status = {
  ok: 200,
  created: 201,
  accepted: 202,
  unauthorized: 401,
  forbidden: 403,
  notFound: 404,
  notImplemented: 501,
} as const;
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

interface Flow {
  sessions: Sessions;
  lending: unknown;
}

const pauseLending = (
  client: APIRequestContext,
  headers: Headers,
  lending: unknown,
): Promise<APIResponse> =>
  client.post(`/api/v1/admin/lendings/${idOf(lending)}/pause`, {
    headers: { ...headers, "Idempotency-Key": "e2e-lending-pause" },
  });

const expectOperationPolling = async (
  client: APIRequestContext,
  sessions: Sessions,
  lending: unknown,
): Promise<void> => {
  const pause = await pauseLending(client, sessions.owner, lending);
  expect(pause.status()).toBe(status.accepted);
  const { location } = pause.headers();
  if (location === undefined || !location.startsWith("/api/v1/operations/")) {
    throw new Error("The response did not have an Operation location");
  }

  const detail = await client.get(location, { headers: sessions.alice });
  expect(detail.status()).toBe(status.ok);
  expect(await detail.json()).toStrictEqual(await pause.json());
  await expectProblem(
    await client.get(location, { headers: sessions.bob }),
    status.notFound,
    "operation.not_found",
  );
  await expectOperationStoreUnavailable(client, sessions, location);
};

const expectOperationStoreUnavailable = async (
  client: APIRequestContext,
  sessions: Sessions,
  location: string,
): Promise<void> => {
  await expectProblem(
    await client.get("/api/v1/borrowers/dev-alice/operations", { headers: sessions.alice }),
    status.notImplemented,
    "api.not_implemented",
  );
  const retryHeaders = { "Idempotency-Key": "e2e-lending-retry" };
  await expectProblem(
    await client.post(`${location}/retry`, { headers: { ...retryHeaders, cookie: "anonymous=1" } }),
    status.unauthorized,
    "auth.unauthenticated",
  );
  await expectProblem(
    await client.post(`${location}/retry`, { headers: { ...sessions.owner, ...retryHeaders } }),
    status.notImplemented,
    "api.not_implemented",
  );
};

const runLendingFlow = async (client: APIRequestContext, origin: string): Promise<Flow> => {
  const sessions: Sessions = {
    owner: sameOriginHeaders(await login(client, "dev-owner", origin), origin),
    alice: sameOriginHeaders(await login(client, "dev-alice", origin), origin),
    bob: sameOriginHeaders(await login(client, "dev-bob", origin), origin),
  };

  await expectBorrowers(client, sessions);
  const lending = await lend(client, sessions);
  await expectBorrowerIsolation(client, sessions, lending);

  return { sessions, lending };
};

// 3 日。作成時の期限（1 日後）より後になる。
const extensionInMilliseconds: number = 259_200_000;

interface Extension {
  expiresAt: string;
  updated: APIResponse;
  seen: APIResponse;
}

const idOf = (value: unknown): string => {
  if (
    typeof value === "object" &&
    value !== null &&
    "id" in value &&
    typeof value.id === "string"
  ) {
    return value.id;
  }
  throw new Error("response has no id");
};

// Backend は末尾の 0 を削った RFC 3339 で返すので、文字列ではなく時刻の値で比べる。
const expiryOf = (value: unknown): number => {
  if (
    typeof value === "object" &&
    value !== null &&
    "expiresAt" in value &&
    typeof value.expiresAt === "string"
  ) {
    return Date.parse(value.expiresAt);
  }
  throw new Error("response has no expiresAt");
};

const extendExpiry = async (
  client: APIRequestContext,
  sessions: Sessions,
  id: string,
): Promise<Extension> => {
  const expiresAt = new Date(Date.now() + extensionInMilliseconds).toISOString();

  const updated = await client.patch(`/api/v1/admin/lendings/${id}`, {
    headers: sessions.owner,
    data: { expiresAt },
  });
  const seen = await lendingOf(client, sessions.alice, "dev-alice");

  return { expiresAt, updated, seen };
};

const expectExtension = async (
  client: APIRequestContext,
  sessions: Sessions,
  lending: unknown,
): Promise<void> => {
  const id = idOf(lending);
  const { expiresAt, updated, seen } = await extendExpiry(client, sessions, id);

  expect(updated.status()).toBe(status.ok);
  const updatedBody: unknown = await updated.json();
  expect(updatedBody).toMatchObject({ id, status: "active", limits });
  expect(expiryOf(updatedBody)).toBe(Date.parse(expiresAt));
  expect(seen.status()).toBe(status.ok);
  const seenBody: unknown = await seen.json();
  expect(seenBody).toMatchObject({ id });
  expect(expiryOf(seenBody)).toBe(Date.parse(expiresAt));
};

it.describe("公開 API の貸出", () => {
  // biome-ignore lint/security/noSecrets: the test title is Japanese prose, not a credential.
  it("貸し手が作った貸出を借り手だけが見られ、延ばした期限も見える", async ({
    request,
  }, testInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);

    // 貸出を作り、借り手だけが見られることを確かめる。
    const { sessions, lending } = await runLendingFlow(request, origin);
    expect(lending).toMatchObject({ borrower: { kind: "user", id: "dev-alice" } });

    // 同じ貸出の期限を貸し手が延ばし、借り手に新しい期限が見えることを確かめる。
    await expectExtension(request, sessions, lending);
    await expectOperationPolling(request, sessions, lending);
  });
});
