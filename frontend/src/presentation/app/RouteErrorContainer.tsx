import type { ReactElement } from "react";
import { useRouteError } from "react-router";
import { RouteErrorView } from "./RouteErrorView.tsx";

const reload = (): void => globalThis.location.reload();

/** 予期しない例外の受け皿。ルートの errorElement に登録する。原因は開発サーバーでだけ表示に渡す。 */
export const RouteErrorContainer = (): ReactElement => {
  const error = useRouteError();
  if (import.meta.env.DEV) {
    return <RouteErrorView detail={String(error)} onReload={reload} />;
  }
  return <RouteErrorView onReload={reload} />;
};
