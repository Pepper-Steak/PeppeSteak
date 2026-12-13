import { type QueryKey, queryOptions } from "@tanstack/react-query";
import { unwrapApiResult } from "./apiErrors.ts";
import type { ApiResult } from "./client.ts";

export interface ApiQueryOptions<Data> {
  readonly queryKey: QueryKey;
  readonly queryFn: () => Promise<Data>;
}

export const apiQueryOptions = <Data>(
  queryKey: QueryKey,
  read: () => Promise<ApiResult<Data>>,
): ApiQueryOptions<Data> => {
  const queryFn = async (): Promise<Data> => unwrapApiResult(await read());
  return { ...queryOptions({ queryFn, queryKey }), queryFn };
};
