import type { ReactElement } from "react";
import { useRouteError } from "react-router";
import { RouteErrorPresentational } from "./RouteErrorPresentational.tsx";

const reload = (): void => globalThis.location.reload();

/** 予期しない例外の受け皿。ルートの errorElement に登録する。原因は開発サーバーでだけ表示に渡す。 */
export const RouteErrorContainer = (): ReactElement => {
  const error = useRouteError();
  if (import.meta.env.DEV) {
    return <RouteErrorPresentational detail={String(error)} onReload={reload} />;
  }
  return <RouteErrorPresentational onReload={reload} />;
};
