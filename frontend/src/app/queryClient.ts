import { QueryClient } from "@tanstack/react-query";
import { ApiQueryError, apiReadRetryLimit, isRetryableApiFailure } from "../api/apiErrors.ts";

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
