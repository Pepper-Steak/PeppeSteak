import { httpStatus } from "../../api/apiErrors.ts";
import type { ApiFailure } from "../../api/client.ts";

export type ApiErrorState =
  | { readonly kind: "session"; readonly returnTo: string }
  | { readonly kind: "forbidden" }
  | { readonly kind: "notfound"; readonly back?: "borrowers" };

export interface ApiErrorRoute {
  readonly to: "/error";
  readonly state: ApiErrorState;
}

export const apiErrorRoute = (failure: ApiFailure, returnTo: string): ApiErrorRoute | undefined => {
  if (failure.kind === "network") {
    return undefined;
  }
  switch (failure.status) {
    case httpStatus.unauthorized:
      return { state: { kind: "session", returnTo }, to: "/error" };
    case httpStatus.forbidden:
      return { state: { kind: "forbidden" }, to: "/error" };
    case httpStatus.notFound:
      return { state: { kind: "notfound" }, to: "/error" };
    default:
      return undefined;
  }
};
