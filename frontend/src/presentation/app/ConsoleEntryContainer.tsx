import type { UseQueryResult } from "@tanstack/react-query";
import { type ReactElement, useEffect, useState } from "react";
import { Navigate } from "react-router";
import type { CurrentUser } from "../../application/identity/session.ts";
import { isUnauthenticated } from "../api/apiErrorRoute.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { LoginPresentational } from "../identity/login/LoginPresentational.tsx";
import { useMe } from "../identity/useMe.ts";
import { Notice } from "../ui/Notice/Notice.tsx";
import { ApiReadFeedback } from "./ApiReadFeedback.tsx";
import { useApiUseCases } from "./apiUseCasesContext.ts";
import { resumeConsole, safeConsoleReturn } from "./consoleReturn.ts";
import "./app.css";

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
    if (savedReturn === undefined) {
      return (
        <LoginPresentational
          busy={me.isFetching}
          introductionTo="/intro"
          onRecheck={recheck}
          state="normal"
        />
      );
    }
    return (
      <LoginPresentational
        busy={me.isFetching}
        introductionTo="/intro"
        onRecheck={recheck}
        state="session"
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
  const { loginReturn } = useApiUseCases();
  const [savedReturn] = useState(() => safeConsoleReturn(loginReturn.read()));
  const signedIn = me.isSuccess;
  useEffect(() => {
    if (signedIn) {
      loginReturn.clear();
    }
  }, [loginReturn, signedIn]);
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
