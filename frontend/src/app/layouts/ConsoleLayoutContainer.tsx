import {
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import type { ReactElement } from "react";
import { Navigate, Outlet, useNavigate } from "react-router";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { sessionApi } from "../../api/identity.ts";
import { lenderActionsOptions } from "../../api/lending.ts";
import type { ActionNotice } from "../../api/operation.ts";
import { Notice } from "../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../components/ui/Stack/Stack.tsx";
import { ownerKey } from "../../features/identity/ownerSelection.ts";
import type { ConsoleRole, CurrentUser } from "../../features/identity/session.ts";
import { useMe } from "../../features/identity/useMe.ts";
import { ApiReadFeedback } from "../../shell/errors/ApiReadFeedback.tsx";
import { browserLoginReturn as loginReturn } from "../../shell/layouts/consolePreferences.ts";
import { ConsoleLayoutPresentational } from "./ConsoleLayoutPresentational.tsx";
import { consoleNav } from "./consoleMenu.ts";
import { useOwnerSelection } from "./useOwnerSelection.ts";
import "../../shell/app.css";

const menuLabels = { borrower: "借り手のメニュー", owner: "貸し手のメニュー" };

const useLogout = (): UseMutationResult<undefined, Error, void> => {
  const navigate = useNavigate();
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (): Promise<undefined> => unwrapApiResult(await sessionApi.logout()),
    onSuccess: (): void | Promise<void> => {
      loginReturn.clear();
      client.clear();
      return navigate("/login", { replace: true });
    },
  });
};

const useActionCount = ({ id, role }: CurrentUser): UseQueryResult<number> =>
  useQuery({
    ...lenderActionsOptions(id),
    enabled: role === "owner",
    select: (actions: readonly ActionNotice[]): number => actions.length,
  });

const AuthenticatedLayout = ({ user }: { readonly user: CurrentUser }): ReactElement => {
  const { scope, switcher } = useOwnerSelection(user);
  const logout = useLogout();
  const count = useActionCount(user);
  const startLogout = (): void => logout.mutate();
  return (
    <ConsoleLayoutPresentational
      items={consoleNav(user.role, count.data)}
      loggingOut={logout.isPending}
      menuLabel={menuLabels[user.role]}
      onLogout={startLogout}
      owner={switcher}
      userName={user.displayName}
    >
      <Stack>
        {logout.error !== null && (
          <ApiReadFeedback
            error={logout.error}
            onRetry={startLogout}
            title="ログアウトできませんでした"
          />
        )}
        {count.error !== null && (
          <ApiReadFeedback
            error={count.error}
            onRetry={count.refetch}
            title="要対応の件数を取得できませんでした"
          />
        )}
        <Outlet context={scope} key={scope.owner && ownerKey(scope.owner)} />
      </Stack>
    </ConsoleLayoutPresentational>
  );
};

export const ConsoleLayoutContainer = ({
  consoleRole,
}: {
  readonly consoleRole: ConsoleRole;
}): ReactElement => {
  const me = useMe();
  if (me.isError) {
    return (
      <main className="ps-standalone">
        <ApiReadFeedback
          error={me.error}
          onRetry={me.refetch}
          title="利用者を取得できませんでした"
        />
      </main>
    );
  }
  if (me.data === undefined) {
    return (
      <main className="ps-standalone">
        <Notice title="利用者を確認中" tone="note" />
      </main>
    );
  }
  if (me.data.role !== consoleRole) {
    return <Navigate replace={true} state={{ kind: "forbidden" }} to="/error" />;
  }
  return <AuthenticatedLayout key={me.data.id} user={me.data} />;
};
