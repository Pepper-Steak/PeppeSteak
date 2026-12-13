// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と固定の API 応答を使う。
import { act, fireEvent, screen, waitFor } from "@testing-library/react";
import type { HttpHandler } from "msw/http";
import { setupServer } from "msw/node";
import { describe, expect, it } from "vitest";
import { browserApiClient } from "../api/client.ts";
import { createGetOperation, toOperation } from "../api/operation.ts";
import type { PollingClock } from "../features/operation/browserOperationPorts.ts";
import type { PollingResult, PollingSignal } from "../features/operation/pollOperation.ts";
import { createOperationPoller } from "../features/operation/pollOperation.ts";
import { mockApiJson } from "./mockApi.ts";
import { OperationPollingExample } from "./OperationPollingExample.tsx";
import { pendingOperation } from "./operationFixture.ts";
import { renderApiContainer } from "./renderApiContainer.tsx";

const ok = 200;
const notFound = 404;
const timeout = 3000;
const immediateTimeout = 1;
const waitsBeforeUnmount = 3;
const instanceList = "/borrowers/{borrowerId}/instances";

const completed = mockApiJson("get", "/operations/{operationId}", ok, {
  body: {
    ...pendingOperation,
    status: "succeeded",
    steps: [{ name: "power_on", status: "succeeded" }],
  },
});
const pending = mockApiJson("get", "/operations/{operationId}", ok, { body: pendingOperation });
const unavailable = mockApiJson("get", "/operations/{operationId}", notFound, {
  body: { code: "operation.not_found", status: notFound, title: "Not found", type: "about:blank" },
});

const listenForInstances = (
  reads: string[],
  ...handlers: HttpHandler[]
): ReturnType<typeof setupServer> => {
  const server = setupServer(
    mockApiJson("get", instanceList, ok, {
      body: { items: [] },
      inspect: (request: Request): void => {
        reads.push(request.url);
      },
    }),
    ...handlers,
  );
  server.listen({ onUnhandledFrame: "error" });
  return server;
};

const startPolling = async (): Promise<void> => {
  await screen.findByText("一覧を取得済み");
  await act(() => {
    fireEvent.click(screen.getByRole("button", { name: "監視を開始" }));
  });
};

describe("照会終了後の一覧の取得", () => {
  it.each([
    { expectedReads: 2, handler: completed, result: "finished", timeoutMs: timeout },
    { expectedReads: 1, handler: pending, result: "timedOut", timeoutMs: immediateTimeout },
    { expectedReads: 1, handler: unavailable, result: "unavailable", timeoutMs: timeout },
  ])(
    "結果が $result のとき一覧を $expectedReads 回取得",
    async ({ expectedReads, handler, result, timeoutMs }) => {
      const reads: string[] = [];
      const server = listenForInstances(reads, handler);
      try {
        renderApiContainer(
          <OperationPollingExample
            operation={toOperation(pendingOperation)}
            timeoutMs={timeoutMs}
          />,
        );
        await startPolling();
        await screen.findByText(result);
        expect(reads).toHaveLength(expectedReads);
      } finally {
        server.close();
      }
    },
  );
});

describe("画面を離れた後の照会", () => {
  it("待機を止め、一覧を再取得しない", async () => {
    const result = Promise.withResolvers<PollingResult>();
    const reads: string[] = [];
    const server = listenForInstances(reads);
    try {
      const view = renderApiContainer(
        <OperationPollingExample
          onResult={result.resolve}
          operation={toOperation(pendingOperation)}
          pollIntervalMs={timeout}
          timeoutMs={timeout}
        />,
      );
      await startPolling();
      view.unmount();
      await expect(result.promise).resolves.toMatchObject({ kind: "aborted" });
      expect(reads).toHaveLength(1);
    } finally {
      server.close();
    }
  });
});

const controlledClock = (waits: (() => void)[]): PollingClock => ({
  now: (): 0 => 0,
  wait: (_milliseconds: number, signal?: PollingSignal): Promise<void> =>
    new Promise<void>((resolve) => {
      const finish = (): void => {
        signal?.removeEventListener("abort", finish);
        resolve();
      };
      signal?.addEventListener("abort", finish);
      waits.push(finish);
    }),
});

const restartAndRead = async (
  results: readonly PollingResult["kind"][],
  waits: readonly (() => void)[],
): Promise<void> => {
  await startPolling();
  await waitFor(() => expect(waits).toHaveLength(1));
  await startPolling();
  await waitFor(() => expect(results).toStrictEqual(["aborted"]));
  const [, release] = waits;
  release?.();
  await waitFor(() => expect(waits).toHaveLength(waitsBeforeUnmount));
};

describe("同じ操作の監視の再開", () => {
  it("古い監視を止め、離脱時には置き換えた監視も止める", async () => {
    const captured: { reads: string[]; results: PollingResult["kind"][]; waits: (() => void)[] } = {
      reads: [],
      results: [],
      waits: [],
    };
    const report = ({ kind }: PollingResult): void => {
      captured.results.push(kind);
    };
    const server = listenForInstances(
      [],
      mockApiJson("get", "/operations/{operationId}", ok, {
        body: pendingOperation,
        inspect: (request: Request): void => {
          captured.reads.push(request.url);
        },
      }),
    );
    try {
      const view = renderApiContainer(
        <OperationPollingExample
          onResult={report}
          poll={createOperationPoller(
            createGetOperation(browserApiClient),
            controlledClock(captured.waits),
          )}
          operation={toOperation(pendingOperation)}
          timeoutMs={timeout}
        />,
      );
      await restartAndRead(captured.results, captured.waits);
      expect(captured.reads).toHaveLength(1);
      view.unmount();
      await waitFor(() => expect(captured.results).toStrictEqual(["aborted", "aborted"]));
    } finally {
      server.close();
    }
  });
});
