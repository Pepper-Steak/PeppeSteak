import type { ApiFailure } from "../../application/api/ApiResult.ts";

const unauthorized = 401;
const forbidden = 403;
const notFound = 404;

export type ApiErrorRoute =
  | { readonly to: "/login"; readonly state: { readonly returnTo: string } }
  | { readonly to: "/error"; readonly state: { readonly kind: "forbidden" | "notfound" } };

export const apiErrorRoute = (failure: ApiFailure, returnTo: string): ApiErrorRoute | undefined => {
  if (failure.kind === "network") {
    return undefined;
  }
  switch (failure.status) {
    case unauthorized:
      return { state: { returnTo }, to: "/login" };
    case forbidden:
      return { state: { kind: "forbidden" }, to: "/error" };
    case notFound:
      return { state: { kind: "notfound" }, to: "/error" };
    default:
      return undefined;
  }
};
