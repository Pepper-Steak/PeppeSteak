import type { ApiFailure } from "../../application/api/ApiResult.ts";

const unauthorized = 401;
const forbidden = 403;
const notFound = 404;

export type ApiErrorState =
  | { readonly kind: "session"; readonly returnTo: string }
  | { readonly kind: "forbidden" }
  | { readonly kind: "notfound"; readonly back?: "borrowers" };

export interface ApiErrorRoute {
  readonly to: "/error";
  readonly state: ApiErrorState;
}

export const isUnauthenticated = (failure: ApiFailure): boolean =>
  failure.kind !== "network" && failure.status === unauthorized;

export const apiErrorRoute = (failure: ApiFailure, returnTo: string): ApiErrorRoute | undefined => {
  if (failure.kind === "network") {
    return undefined;
  }
  switch (failure.status) {
    case unauthorized:
      return { state: { kind: "session", returnTo }, to: "/error" };
    case forbidden:
      return { state: { kind: "forbidden" }, to: "/error" };
    case notFound:
      return { state: { kind: "notfound" }, to: "/error" };
    default:
      return undefined;
  }
};
