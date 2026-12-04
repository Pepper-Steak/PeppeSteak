import type { ApiFailure } from "./ApiResult.ts";

const firstServerError = 500;
const lastServerError = 599;
const notImplemented = 501;

export const apiReadRetryLimit = 2;

export const isRetryableApiFailure = (failure: ApiFailure): boolean => {
  if (failure.kind === "network") {
    return true;
  }
  const { status } = failure;
  return (
    status !== undefined &&
    status >= firstServerError &&
    status <= lastServerError &&
    status !== notImplemented
  );
};
