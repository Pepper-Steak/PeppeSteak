// biome-ignore-all lint/security/noSecrets: 合成の VM 操作データを使う。
import { describe, expect, it } from "vitest";
import type { ApiResult } from "../application/api/ApiResult.ts";
import type { Operation } from "../application/operation/operation.ts";
import {
  createActionScenario,
  createDeferredActionScenario,
  makePoller,
  readyResult,
  runningOperation,
} from "./instance-detail-action-test-helpers.ts";

const conflictStatus = 409;
const expectedRetryKeyCount = 3;

const hasSingleRequest = (
  scenario: ReturnType<typeof createDeferredActionScenario>,
  isBusy: boolean,
): boolean =>
  scenario.state.get().busy === isBusy &&
  scenario.sentKeys.length === 1 &&
  scenario.sentKeys[0] === "request-1";

describe("操作の冪等性", () => {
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

describe("二度押しの防止", () => {
  it("処理中の連続クリックでは操作を二度送らない", async () => {
    const scenario = createDeferredActionScenario();

    const first = scenario.handlers.onStop();
    const second = scenario.handlers.onStop();
    await Promise.resolve();
    expect(scenario.nextKey()).toBe(1);
    expect(hasSingleRequest(scenario, true)).toBe(true);
    scenario.releasePoll(readyResult());
    await Promise.all([first, second]);
    expect(hasSingleRequest(scenario, false)).toBe(true);
  });
});
