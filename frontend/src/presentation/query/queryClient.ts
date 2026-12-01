import { QueryClient } from "@tanstack/react-query";
import { ApiQueryError } from "../api/apiErrors.ts";

const serverError = 500;
const notImplemented = 501;

const shouldRetry = (failureCount: number, error: Error): boolean => {
  if (failureCount >= 2 || !(error instanceof ApiQueryError)) {
    return false;
  }
  const { failure } = error;
  if (failure.kind === "network") {
    return true;
  }
  return (
    failure.status !== undefined &&
    failure.status >= serverError &&
    failure.status !== notImplemented
  );
};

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
