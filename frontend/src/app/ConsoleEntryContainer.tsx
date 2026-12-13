import type { UseQueryResult } from "@tanstack/react-query";
import { type ReactElement, useEffect, useState } from "react";
import { Navigate } from "react-router";
import { ApiQueryError } from "../api/apiErrors.ts";
import { Notice } from "../components/ui/Notice/Notice.tsx";
import { LoginPresentational } from "../features/identity/login/LoginPresentational.tsx";
import type { CurrentUser } from "../features/identity/session.ts";
import { useMe } from "../features/identity/useMe.ts";
import { ApiReadFeedback } from "../shell/errors/ApiReadFeedback.tsx";
import { isUnauthenticated } from "../shell/errors/apiErrorRoute.ts";
import { browserLoginReturn as loginReturn } from "../shell/layouts/consolePreferences.ts";
import { resumeConsole, safeConsoleReturn } from "./consoleReturn.ts";
import "../shell/app.css";

type FailedMe = Extract<UseQueryResult<CurrentUser>, { isError: true }>;

const EntryFailure = ({
  login,
  me,
  savedReturn,
}: {
  readonly login: boolean;
  readonly me: FailedMe;
  readonly savedReturn: string | undefined;
}): ReactElement => {
  if (me.error instanceof ApiQueryError && isUnauthenticated(me.error.failure)) {
    if (!login) {
      return <Navigate replace={true} to="/login" />;
    }
    const recheck = (): void => {
      me.refetch().catch(() => undefined);
    };
    // TODO(#98): IdP 接続時に未登録・除外の応答をログイン画面へ対応付ける。
    let state: "normal" | "session" = "normal";
    if (savedReturn !== undefined) {
      state = "session";
    }
    return (
      <LoginPresentational
        busy={me.isFetching}
        introductionTo="/intro"
        onRecheck={recheck}
        state={state}
      />
    );
  }
  return (
    <main className="ps-standalone">
      <ApiReadFeedback error={me.error} onRetry={me.refetch} title="利用者を取得できませんでした" />
    </main>
  );
};

export const ConsoleEntryContainer = ({
  login = false,
}: {
  readonly login?: boolean;
}): ReactElement => {
  const me = useMe();
  const [savedReturn] = useState(() => safeConsoleReturn(loginReturn.read()));
  const signedIn = me.isSuccess;
  useEffect(() => {
    if (signedIn) {
      loginReturn.clear();
    }
  }, [signedIn]);
  if (me.isError) {
    return <EntryFailure login={login} me={me} savedReturn={savedReturn} />;
  }
  if (me.data === undefined) {
    return (
      <main className="ps-standalone">
        <Notice title="利用者を確認中" tone="note" />
      </main>
    );
  }
  return <Navigate replace={true} to={resumeConsole(me.data.role, savedReturn)} />;
};
