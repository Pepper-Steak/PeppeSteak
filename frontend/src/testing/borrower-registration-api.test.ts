// biome-ignore-all lint/security/noSecrets: 招待トークンなどの応答は合成データ。
import type { HttpHandler } from "msw/http";
import { setupServer } from "msw/node";
import { describe, expect, it, vi } from "vitest";
import { createBorrowerRegistration } from "../application/lending/registerBorrower.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { createBorrowerRegistrationApi } from "../infrastructure/lending/borrowerRegistrationApi.ts";
import { mockApiJson, mockApiNetworkError, mockApiOrigin } from "./mockApi.ts";

const created = 201;
const invalid = 422;
const unauthorized = 401;
const forbidden = 403;
const notFound = 404;
const conflict = 409;
const unavailable = 503;
const userId = "user-demo";
const displayName = "テスト借り手";
const terms = {
  expiresAt: "2027-01-10T00:00:00Z",
  limits: { cpuCores: 2, instanceCount: 1, memoryMiB: 2048, publicNameCount: 0, storageGiB: 10 },
};
const invitation = {
  expiresAt: "2026-12-12T00:00:00Z",
  token: "synthetic-invite-not-a-real-token",
};
const borrower = { id: userId, kind: "user" } as const;
const lending = {
  ...terms,
  borrower,
  id: "lending-demo",
  status: "active",
  usage: { cpuCores: 0, instanceCount: 0, memoryMiB: 0, publicNameCount: 0, storageGiB: 0 },
} as const;

const issueMock = (inspect: (request: Request) => void): HttpHandler =>
  mockApiJson("post", "/admin/users", created, {
    body: {
      invitation,
      user: { displayName, externalIdentities: [], id: userId, role: "borrower" },
    },
    inspect,
  });

const registration = createBorrowerRegistration(
  createBorrowerRegistrationApi(createApiClient(mockApiOrigin)),
);

type Rejected = Parameters<typeof registration.retryRejectedLending>[0];

const rejectedLending = async (): Promise<Rejected> => {
  const result = await registration.register(displayName, terms);
  if (result.kind !== "lending-rejected") {
    throw new Error("Expected rejected lending");
  }
  return result;
};

describe("借り手の登録 API", () => {
  it("招待で受け取った利用者 ID で貸出を作成する", async () => {
    const userRequest = vi.fn<(request: Request) => void>();
    const lendingRequest = vi.fn<(request: Request) => void>();
    const server = setupServer(
      issueMock(userRequest),
      mockApiJson("post", "/admin/lendings", created, { body: lending, inspect: lendingRequest }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      await expect(registration.register(displayName, terms)).resolves.toStrictEqual({
        invitation: { ...invitation, userId },
        kind: "complete",
        lendingId: lending.id,
      });
      expect(userRequest).toHaveBeenCalledBefore(lendingRequest);
      const [first] = lendingRequest.mock.calls;
      await expect(first?.[0].json()).resolves.toMatchObject({ ...terms, borrower });
    } finally {
      server.close();
    }
  });

  it("貸出の入力エラーでは発行済みの招待を保持し、貸出だけ再試行する", async () => {
    const issueRequest = vi.fn<(request: Request) => void>();
    const server = setupServer(
      issueMock(issueRequest),
      mockApiJson("post", "/admin/lendings", invalid, {
        body: { code: "request.invalid", status: invalid, title: "Invalid", type: "about:blank" },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      const failure = await rejectedLending();
      server.use(mockApiJson("post", "/admin/lendings", created, { body: lending }));
      await expect(registration.retryRejectedLending(failure, terms)).resolves.toMatchObject({
        kind: "complete",
        lendingId: lending.id,
      });
      expect(issueRequest).toHaveBeenCalledTimes(1);
    } finally {
      server.close();
    }
  });

  it.each([
    ["/admin/users", "verify-user"],
    ["/admin/lendings", "verify-lending"],
  ] as const)("通信が不明な %s は再送しない", async (path, kind) => {
    const server = setupServer(mockApiNetworkError("post", path), issueMock(vi.fn()));
    server.listen({ onUnhandledFrame: "error" });
    try {
      await expect(registration.register(displayName, terms)).resolves.toMatchObject({ kind });
    } finally {
      server.close();
    }
  });
});

describe("借り手の登録 API の失敗の分け方", () => {
  it.each([
    [unauthorized, "auth.unauthenticated"],
    [forbidden, "auth.owner_required"],
  ] as const)("招待の発行が %i なら、確認ではなく失敗として返す", async (status, code) => {
    const server = setupServer(
      mockApiJson("post", "/admin/users", status, {
        body: { code, status, title: "Rejected", type: "about:blank" },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      await expect(registration.register(displayName, terms)).resolves.toMatchObject({
        failure: { status },
        kind: "invitation-rejected",
      });
    } finally {
      server.close();
    }
  });

  it.each([
    [forbidden, "lending-rejected"],
    [notFound, "lending-rejected"],
    [conflict, "verify-lending"],
    [unavailable, "verify-lending"],
  ] as const)("貸出の作成が %i なら %s として返す", async (status, kind) => {
    const server = setupServer(
      issueMock(vi.fn()),
      mockApiJson("post", "/admin/lendings", status, {
        body: { code: "request.rejected", status, title: "Rejected", type: "about:blank" },
      }),
    );
    server.listen({ onUnhandledFrame: "error" });
    try {
      await expect(registration.register(displayName, terms)).resolves.toMatchObject({ kind });
    } finally {
      server.close();
    }
  });
});
