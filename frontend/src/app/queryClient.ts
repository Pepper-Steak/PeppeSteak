import { type Query, QueryCache, QueryClient } from "@tanstack/react-query";
import { ApiQueryError, apiReadRetryLimit, isRetryableApiFailure } from "../api/apiErrors.ts";
import { type CurrentUser, sessionOptions } from "../api/identity.ts";

const shouldRetry = (failureCount: number, error: Error): boolean =>
  failureCount < apiReadRetryLimit &&
  error instanceof ApiQueryError &&
  isRetryableApiFailure(error.failure);

const isSameViewer = (a: CurrentUser, b: CurrentUser): boolean =>
  a.id === b.id && a.role === b.role;

export const createQueryClient = (): QueryClient => {
  const { queryKey } = sessionOptions();
  let previousViewer: CurrentUser | undefined;
  const queryCache = new QueryCache({
    onSuccess: (_data: unknown, query: Query<unknown, unknown>): void => {
      if (query !== queryCache.find({ exact: true, queryKey })) {
        return;
      }
      const viewer = client.getQueryData(queryKey);
      if (
        previousViewer !== undefined &&
        viewer !== undefined &&
        !isSameViewer(previousViewer, viewer)
      ) {
        client.getMutationCache().clear();
        client.removeQueries({ predicate: (candidate: Query) => candidate !== query });
      }
      previousViewer = viewer;
    },
  });
  const client = new QueryClient({
    queryCache,
    defaultOptions: {
      mutations: { retry: false },
      queries: {
        refetchOnReconnect: true,
        refetchOnWindowFocus: false,
        retry: shouldRetry,
      },
    },
  });
  return client;
};
