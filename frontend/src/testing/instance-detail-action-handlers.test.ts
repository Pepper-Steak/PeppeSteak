// biome-ignore-all lint/security/noSecrets: 合成の VM 操作データを使う。
import { describe, expect, it } from "vitest";
import type { ApiResult } from "../application/api/ApiResult.ts";
import type { Operation } from "../application/operation/operation.ts";
import type { PollingResult } from "../application/operation/pollOperation.ts";
import {
  createActionScenario,
  createDeferredActionScenario,
  makePoller,
  type PollingArguments,
  type PollingRun,
  readyResult,
  runningOperation,
} from "./instance-detail-action-test-helpers.ts";

const conflictStatus = 409;
const expectedRetryKeyCount = 3;
const expectedAffectedQueryKeyCount = 3;

const hasSingleRequest = (
  scenario: ReturnType<typeof createDeferredActionScenario>,
  isBusy: boolean,
): boolean =>
  scenario.state.get().busy === isBusy &&
  scenario.sentKeys.length === 1 &&
  scenario.sentKeys[0] === "request-1";

describe("冪等キーを再利用する条件", () => {
  it("4xx を受け取った後は新しいキーで再送する", async () => {
    const conflict: ApiResult<Operation> = {
      code: "request.concurrent_update",
      errors: [],
      kind: "problem",
      status: conflictStatus,
    };
    const scenario = createActionScenario(makePoller([readyResult()]), [conflict]);

    await scenario.handlers.onStop();
    await scenario.handlers.onStop();

    expect(scenario.sentKeys).toStrictEqual(["request-1", "request-2"]);
    expect(scenario.nextKey()).toBe(2);
  });

  it("一時失敗の再送は同じキーを使い、完了後の停止取消には新しいキーを使う", async () => {
    const scenario = createActionScenario(
      makePoller([
        { error: { kind: "network" }, kind: "unavailable", operation: runningOperation },
        readyResult(),
        readyResult(),
        readyResult(),
      ]),
    );

    await scenario.handlers.onStart();
    expect(scenario.state.get().error).toBe(
      "操作の進み具合を取得できませんでした。操作履歴を確認してください。",
    );
    await scenario.handlers.onStart();
    await scenario.handlers.onStop();
    expect(scenario.state.get().stopped).toBe(true);
    await scenario.handlers.onUndoStop();

    expect(scenario.sentKeys).toStrictEqual(["request-1", "request-1", "request-2", "request-3"]);
    expect(scenario.nextKey()).toBe(expectedRetryKeyCount);
  });
});

describe("別の操作後の冪等キー", () => {
  it("別の操作を完了した後に古い冪等キーを復活させない", async () => {
    const scenario = createActionScenario(
      makePoller([
        { error: { kind: "network" }, kind: "unavailable", operation: runningOperation },
        readyResult(),
        readyResult(),
      ]),
    );

    await scenario.handlers.onStop();
    await scenario.handlers.onStart();
    await scenario.handlers.onStop();

    expect(scenario.sentKeys).toStrictEqual(["request-1", "request-2", "request-3"]);
    expect(scenario.nextKey()).toBe(expectedRetryKeyCount);
  });
});

describe("削除中の詳細画面", () => {
  it("削除完了後に存在しないVMの詳細を再取得しない", async () => {
    let affectedKeys: PollingArguments[2] = [];
    const poll: PollingRun = (
      _operation: PollingArguments[0],
      _options: PollingArguments[1],
      keys: PollingArguments[2],
    ): Promise<PollingResult> => {
      affectedKeys = keys;
      return Promise.resolve(readyResult());
    };
    const scenario = createActionScenario(poll);

    await scenario.handlers.onConfirmDelete();

    expect(affectedKeys).toHaveLength(expectedAffectedQueryKeyCount);
    expect(scenario.state.get().deleting).toBe(true);
    expect(
      affectedKeys.some(
        (key) => JSON.stringify(key) === JSON.stringify(["compute", "instances", "alice", "vm-1"]),
      ),
    ).toBe(false);
  });

  it("削除操作が失敗したらVMの読み込みを再開する", async () => {
    const failedOperation: Operation = { ...runningOperation, status: "failed" };
    const scenario = createActionScenario(makePoller([readyResult(failedOperation)]));

    await scenario.handlers.onConfirmDelete();

    expect(scenario.state.get().deleting).toBe(false);
  });

  it.each([
    {
      label: "進捗を取得できない場合",
      result: { error: { kind: "network" }, kind: "unavailable", operation: runningOperation },
    },
    { label: "タイムアウトした場合", result: { kind: "timedOut", operation: runningOperation } },
    { label: "中止された場合", result: { kind: "aborted", operation: runningOperation } },
  ] as const)("削除が$labelもVMの読み込みを再開する", async ({ result }) => {
    const scenario = createActionScenario(makePoller([result]));

    await scenario.handlers.onConfirmDelete();

    expect(scenario.state.get().deleting).toBe(false);
  });

  it("削除の送信が503で失敗した場合もVMの読み込みを再開する", async () => {
    const unavailable: ApiResult<Operation> = {
      code: "server.unavailable",
      errors: [],
      kind: "problem",
      status: 503,
    };
    const scenario = createActionScenario(makePoller([]), [], [unavailable]);

    await scenario.handlers.onConfirmDelete();

    expect(scenario.state.get().deleting).toBe(false);
  });
});

describe("二度押しの防止", () => {
  it("処理中の連続クリックでは操作を二度送らない", async () => {
    const scenario = createDeferredActionScenario();

    const first = scenario.handlers.onStop();
    const second = scenario.handlers.onStop();
    await scenario.pollStarted;
    expect(scenario.nextKey()).toBe(1);
    expect(hasSingleRequest(scenario, true)).toBe(true);
    scenario.releasePoll(readyResult());
    await Promise.all([first, second]);
    expect(hasSingleRequest(scenario, false)).toBe(true);
  });
});
