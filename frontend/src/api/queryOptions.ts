import { type DataTag, type QueryKey, queryOptions } from "@tanstack/react-query";
import { unwrapApiResult } from "./apiErrors.ts";
import type { ApiResult } from "./client.ts";

export interface ApiQueryOptions<Data, Key extends QueryKey = QueryKey> {
  readonly queryKey: DataTag<Key, Data, Error>;
  readonly queryFn: () => Promise<Data>;
}

export const apiQueryOptions = <Data, Key extends QueryKey>(
  queryKey: Key,
  read: () => Promise<ApiResult<Data>>,
): ApiQueryOptions<Data, Key> => {
  const queryFn = async (): Promise<Data> => unwrapApiResult(await read());
  return { ...queryOptions({ queryFn, queryKey }), queryFn };
};
