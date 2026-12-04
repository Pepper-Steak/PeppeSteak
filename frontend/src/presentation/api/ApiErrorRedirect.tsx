import type { ReactElement } from "react";
import { Navigate, useLocation } from "react-router";
import type { ApiFailure } from "../../application/api/ApiResult.ts";
import { apiErrorRoute } from "./apiErrorRoute.ts";

export const ApiErrorRedirect = ({
  failure,
}: {
  readonly failure: ApiFailure;
}): ReactElement | undefined => {
  const { pathname, search, hash } = useLocation();
  const destination = apiErrorRoute(failure, `${pathname}${search}${hash}`);
  if (destination === undefined || destination.to === pathname) {
    return undefined;
  }
  return <Navigate replace={true} state={destination.state} to={destination.to} />;
};
