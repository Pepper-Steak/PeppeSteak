// biome-ignore-all lint/security/noSecrets: 合成のテスト画面で日本語のラベルを使う。
import { useMutation, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { Operation } from "../application/operation/operation.ts";
import type { PollingResult } from "../application/operation/pollOperation.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { ownerQueryKey } from "../presentation/query/queryKeys.ts";
import { useOperationPolling } from "../presentation/query/useOperationPolling.ts";
import { mockApiOrigin } from "./mockApi.ts";

const startLabel = "監視を開始";
const loadedLabel = "一覧を取得済み";
const borrowerId = "user-1";
const intervalMs = 5;
const key = ownerQueryKey("compute", { id: borrowerId, kind: "user" }, "instances");

const loadInstances = async (): Promise<number> => {
  const { data } = await createApiClient(mockApiOrigin).request(
    "get",
    "/borrowers/{borrowerId}/instances",
    {
      params: { path: { borrowerId } },
    },
  );
  if (data === undefined) {
    throw new Error("一覧取得に失敗");
  }
  return data.items.length;
};

interface Props {
  readonly operation: Operation;
  readonly timeoutMs: number;
  readonly pollIntervalMs?: number;
  readonly onResult?: (result: PollingResult) => void;
}

export const OperationPollingExample = ({
  operation,
  timeoutMs,
  onResult,
  pollIntervalMs = intervalMs,
}: Props): ReactElement => {
  const instances = useQuery({ queryFn: loadInstances, queryKey: key });
  const run = useOperationPolling();
  const { data, mutate } = useMutation({
    mutationFn: async (): Promise<PollingResult> => {
      const result = await run(operation, { intervalMs: pollIntervalMs, timeoutMs }, [key]);
      onResult?.(result);
      return result;
    },
  });
  const start = (): void => mutate();
  return (
    <>
      <button onClick={start} type="button">
        {startLabel}
      </button>
      <p>{instances.data !== undefined && loadedLabel}</p>
      <p>{data?.kind}</p>
    </>
  );
};
