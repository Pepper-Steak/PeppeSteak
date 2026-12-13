import { QueryClient } from "@tanstack/react-query";
import { ApiQueryError } from "../api/apiErrors.ts";
import { apiReadRetryLimit, isRetryableApiFailure } from "../api/readRetryPolicy.ts";

const shouldRetry = (failureCount: number, error: Error): boolean =>
  failureCount < apiReadRetryLimit &&
  error instanceof ApiQueryError &&
  isRetryableApiFailure(error.failure);

export const createQueryClient = (): QueryClient =>
  new QueryClient({
    defaultOptions: {
      mutations: { retry: false },
      queries: {
        refetchOnReconnect: true,
        refetchOnWindowFocus: false,
        retry: shouldRetry,
      },
    },
  });
