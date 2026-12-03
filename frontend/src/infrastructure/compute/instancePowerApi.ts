import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { InstancePowerPort } from "../../application/compute/instancePower.ts";
import type { Operation } from "../../application/operation/operation.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import { toOperation } from "../operation/operationApi.ts";

export const createInstancePowerApi = (client: ApiClient): InstancePowerPort => ({
  start: (instanceId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        client.request("post", "/instances/{instanceId}/start", {
          params: { header: { "Idempotency-Key": key }, path: { instanceId } },
        }),
      toOperation,
    ),
});
