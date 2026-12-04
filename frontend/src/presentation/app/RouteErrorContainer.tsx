import type { ReactElement } from "react";
import { isRouteErrorResponse, useRouteError } from "react-router";
import { RouteErrorPresentational } from "./RouteErrorPresentational.tsx";

const reload = (): void => globalThis.location.reload();

const debugDetail = (error: unknown): string | undefined => {
  if (!import.meta.env.DEV) {
    return undefined;
  }
  if (isRouteErrorResponse(error)) {
    return error.statusText || undefined;
  }
  if (error instanceof Error) {
    return error.message;
  }
  return String(error);
};

/** 予期しない例外の受け皿。ルートの errorElement に登録する。 */
export const RouteErrorContainer = (): ReactElement => {
  const error = useRouteError();
  const detail = debugDetail(error);
  let status: number | undefined;
  if (isRouteErrorResponse(error)) {
    ({ status } = error);
  }
  return <RouteErrorPresentational detail={detail} onReload={reload} status={status} />;
};
