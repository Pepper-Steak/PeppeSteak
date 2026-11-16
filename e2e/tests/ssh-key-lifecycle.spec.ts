// biome-ignore lint/correctness/noUnresolvedImports: Playwright re-exports this type through its package declarations, which TypeScript resolves.
import { type APIRequestContext, expect, test as it } from "@playwright/test";

const status = { ok: 200, created: 201, noContent: 204, notFound: 404 } as const;
const authorizedKey =
  "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEB e2e";
const fingerprintPattern = /^SHA256:/u;

interface SshKey {
  id: string;
  name: string;
  fingerprint: string;
}

const isSshKey = (value: unknown): value is SshKey =>
  typeof value === "object" &&
  value !== null &&
  "id" in value &&
  typeof value.id === "string" &&
  "name" in value &&
  typeof value.name === "string" &&
  "fingerprint" in value &&
  typeof value.fingerprint === "string";

const login = async (
  client: APIRequestContext,
  userId: string,
  origin: string,
): Promise<string> => {
  const response = await client.post(`/dev/login/${userId}`, {
    headers: { origin, "sec-fetch-site": "same-origin" },
  });
  expect(response.status()).toBe(status.noContent);

  const cookie = response.headers()["set-cookie"]?.split(";")[0];
  if (cookie === undefined || !cookie.startsWith("__Host-session=")) {
    throw new Error("development login did not return a session cookie");
  }

  return cookie;
};

const sameOriginHeaders = (session: string, origin: string): Record<string, string> => ({
  cookie: session,
  origin,
  "sec-fetch-site": "same-origin",
});

const profileFor = async (
  client: APIRequestContext,
  headers: Record<string, string>,
): Promise<unknown> => {
  const response = await client.get("/api/v1/me", { headers });
  expect(response.status()).toBe(status.ok);

  return response.json();
};

const registerKey = async (
  client: APIRequestContext,
  headers: Record<string, string>,
): Promise<SshKey> => {
  const response = await client.post("/api/v1/ssh-keys", {
    headers,
    data: { name: "e2e-laptop", publicKey: authorizedKey },
  });
  expect(response.status()).toBe(status.created);

  const key: unknown = await response.json();
  if (!isSshKey(key)) {
    throw new Error("SSH key registration returned an invalid response");
  }
  expect(key.name).toBe("e2e-laptop");
  expect(key.fingerprint.startsWith("SHA256:")).toBe(true);

  return key;
};

const keysFor = async (
  client: APIRequestContext,
  headers: Record<string, string>,
): Promise<unknown> => {
  const response = await client.get("/api/v1/ssh-keys", { headers });
  expect(response.status()).toBe(status.ok);

  return response.json();
};

const expectUserIsolation = async (
  client: APIRequestContext,
  aliceHeaders: Record<string, string>,
  bobHeaders: Record<string, string>,
  key: SshKey,
): Promise<void> => {
  expect(await keysFor(client, aliceHeaders)).toMatchObject({ items: [key] });
  expect(await keysFor(client, bobHeaders)).toMatchObject({ items: [] });

  const deletion = await client.delete(`/api/v1/ssh-keys/${key.id}`, { headers: bobHeaders });
  expect(deletion.status()).toBe(status.notFound);
  expect(await deletion.json()).toMatchObject({
    status: status.notFound,
    code: "ssh_key.not_found",
  });
};

const deleteOwnedKey = async (
  client: APIRequestContext,
  headers: Record<string, string>,
  key: SshKey,
): Promise<void> => {
  const deletion = await client.delete(`/api/v1/ssh-keys/${key.id}`, { headers });
  expect(deletion.status()).toBe(status.noContent);
  expect(await keysFor(client, headers)).toMatchObject({ items: [] });
};

const expectProfiles = async (
  client: APIRequestContext,
  aliceHeaders: Record<string, string>,
  bobHeaders: Record<string, string>,
): Promise<void> => {
  await expect(profileFor(client, aliceHeaders)).resolves.toMatchObject({
    id: "dev-alice",
    role: "borrower",
  });
  await expect(profileFor(client, bobHeaders)).resolves.toMatchObject({
    id: "dev-bob",
    role: "borrower",
  });
};

const runSshKeyFlow = async (client: APIRequestContext, origin: string): Promise<string> => {
  const aliceHeaders = sameOriginHeaders(await login(client, "dev-alice", origin), origin);
  const bobHeaders = sameOriginHeaders(await login(client, "dev-bob", origin), origin);
  await expectProfiles(client, aliceHeaders, bobHeaders);

  const key = await registerKey(client, aliceHeaders);
  await expectUserIsolation(client, aliceHeaders, bobHeaders, key);
  await deleteOwnedKey(client, aliceHeaders, key);

  return key.fingerprint;
};

// biome-ignore lint/security/noSecrets: the flow uses only a synthetic public SSH key fixture.
it("SSH 鍵の利用者フローを実プロセスの公開 API で確認する", async ({ request }, testInfo) => {
  const baseUrl = testInfo.project.use.baseURL;
  if (typeof baseUrl !== "string") {
    throw new Error("Playwright baseURL must point to the temporary PeppeSteak process");
  }
  expect(await runSshKeyFlow(request, new URL(baseUrl).origin)).toMatch(fingerprintPattern);
});
