import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { HttpHandler } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok, personal } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { pendingOperation } from "../../../testing/operationFixture.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

type Operation = components["schemas"]["Operation"];
const route = "/console/borrower/operations";
const listPath = "/borrowers/{borrowerId}/operations";
const operationPath = "/operations/{operationId}";
const retryPath = "/operations/{operationId}/retry";
const retryLabel = "再試行";
const nonEmptyKey = /\S/u;
const accepted = 202;
const unavailable = 503;
const pollNoticeTimeoutMs = 6500;
const testTimeoutMs = 8500;
const borrower: Operation["borrower"] = { id: personal.id, kind: personal.kind };
const queued: Operation = { ...pendingOperation, borrower, requestedBy: personal.id };
const failed: Operation = {
  ...queued,
  failure: { code: "test.operation_failed", step: "power_on" },
  status: "failed",
  steps: [{ name: "power_on", status: "failed" }],
};

const mountRetry = (...handlers: HttpHandler[]): ReturnType<typeof listenConsole> =>
  listenConsole(
    mockMe(),
    mockApiJson("get", listPath, ok, { body: { items: [failed] } }),
    ...handlers,
  );

const captureKey =
  (keys: (string | null)[]): ((request: Request) => void) =>
  (request: Request): void => {
    keys.push(request.headers.get("Idempotency-Key"));
  };

const clickRetry = async (): Promise<void> => {
  await userEvent.setup().click(await screen.findByRole("button", { name: retryLabel }));
};

const waitForTwoKeys = (keys: (string | null)[]): Promise<(string | null)[]> =>
  waitFor(() => {
    if (keys.length !== 2) {
      throw new Error("再試行のリクエストが2件ではありません。");
    }
    return keys;
  });

const retryAfterReadFailure = async (server: ReturnType<typeof listenConsole>): Promise<void> => {
  server.use(mockApiJson("get", operationPath, ok, { body: failed }));
  await clickRetry();
};

describe("借り手の再試行が受け付けられなかったとき", () => {
  it.each([
    {
      code: "operation.not_retryable",
      message: "この操作は現在再試行できません。",
      status: 409,
    },
    {
      code: "request.idempotency_mismatch",
      message: "送信済みの依頼と内容が異なります。",
      status: 422,
    },
  ] as const)(
    "受付が$statusなら案内を出し、押し直すと新しいキーを送る",
    async ({ code, message, status }) => {
      const keys: (string | null)[] = [];
      const server = mountRetry(
        mockApiJson("post", retryPath, status, {
          body: { code, status, title: "Retry rejected", type: "about:blank" },
          inspect: captureKey(keys),
        }),
      );
      try {
        renderConsole(route);
        await clickRetry();
        expect(await screen.findByText(message)).toBeDefined();
        await clickRetry();
        expect(await waitForTwoKeys(keys)).toStrictEqual([
          expect.stringMatching(nonEmptyKey),
          expect.stringMatching(nonEmptyKey),
        ]);
        expect(keys[1]).not.toBe(keys[0]);
      } finally {
        server.close();
      }
    },
  );
});

describe("借り手の再試行が受け付けられた後の照会", () => {
  it(
    "受付後の照会で失敗が確定したときは未完了の案内を出す",
    async () => {
      const server = mountRetry(
        mockApiJson("post", retryPath, accepted, { body: queued }),
        mockApiJson("get", operationPath, ok, { body: failed }),
      );
      try {
        renderConsole(route);
        await clickRetry();
        expect(
          await screen.findByText(
            "再試行した操作が完了しませんでした。操作履歴を確認してください。",
            {},
            { timeout: pollNoticeTimeoutMs },
          ),
        ).toBeDefined();
      } finally {
        server.close();
      }
    },
    testTimeoutMs,
  );

  it(
    "受付後の照会が503で失敗したら、押し直しても同じキーを送る",
    async () => {
      const keys: (string | null)[] = [];
      const server = mountRetry(
        mockApiJson("post", retryPath, accepted, { body: queued, inspect: captureKey(keys) }),
        mockApiJson("get", operationPath, unavailable, {
          body: {
            code: "test.unavailable",
            status: unavailable,
            title: "Unavailable",
            type: "about:blank",
          },
        }),
      );
      try {
        renderConsole(route);
        await clickRetry();
        expect(
          await screen.findByText(
            "操作の進み具合を取得できませんでした。再試行してください。",
            {},
            { timeout: pollNoticeTimeoutMs },
          ),
        ).toBeDefined();
        await retryAfterReadFailure(server);
        expect(await waitForTwoKeys(keys)).toStrictEqual([
          expect.stringMatching(nonEmptyKey),
          keys[0],
        ]);
      } finally {
        server.close();
      }
    },
    testTimeoutMs,
  );
});
