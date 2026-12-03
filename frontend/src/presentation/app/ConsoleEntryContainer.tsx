import type { UseQueryResult } from "@tanstack/react-query";
import { type ReactElement, useEffect, useState } from "react";
import { Navigate } from "react-router";
import type { CurrentUser } from "../../application/identity/session.ts";
import { isUnauthenticated } from "../api/apiErrorRoute.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { useMe } from "../identity/useMe.ts";
import { Button } from "../ui/Button/Button.tsx";
import { Notice } from "../ui/Notice/Notice.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { ApiReadFeedback } from "./ApiReadFeedback.tsx";
import { useApiUseCases } from "./apiUseCasesContext.ts";
import { resumeConsole } from "./consoleReturn.ts";
import "./app.css";

const checkLoginLabel = "ログイン状態を確認";
const loginMessage = "Google・GitHub でのログインは準備中です。";

type FailedMe = Extract<UseQueryResult<CurrentUser>, { isError: true }>;

const EntryFailure = ({
  login,
  me,
}: {
  readonly login: boolean;
  readonly me: FailedMe;
}): ReactElement => {
  if (me.error instanceof ApiQueryError && isUnauthenticated(me.error.failure)) {
    if (!login) {
      return <Navigate replace={true} to="/login" />;
    }
    return (
      <main className="ps-standalone">
        <PageHeader title="ログイン" />
        <Notice title={loginMessage} tone="note" />
        <Button busy={me.isFetching} onClick={me.refetch}>
          {checkLoginLabel}
        </Button>
      </main>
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
  const [savedReturn] = useState(() => loginReturn.read());
  const signedIn = me.isSuccess;
  useEffect(() => {
    if (signedIn) {
      loginReturn.clear();
    }
  }, [loginReturn, signedIn]);
  if (me.isError) {
    return <EntryFailure login={login} me={me} />;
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
