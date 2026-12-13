import type { ReactElement } from "react";
import { Outlet } from "react-router";
import { Notice } from "../../components/ui/Notice/Notice.tsx";
import { useConsoleScope } from "../../shell/layouts/consoleScope.ts";

export const BorrowerOwnerLayout = (): ReactElement => {
  const scope = useConsoleScope();
  if (scope.owner === undefined) {
    return <Notice title="表示できる持ち主がありません。" tone="note" />;
  }
  return <Outlet context={scope} />;
};
