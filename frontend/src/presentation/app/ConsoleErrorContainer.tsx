import { useQueryClient } from "@tanstack/react-query";
import { type ReactElement, useEffect } from "react";
import { useLocation, useNavigate } from "react-router";
import { useApiUseCases } from "./apiUseCasesContext.ts";
import { ConsoleErrorPresentational } from "./ConsoleErrorPresentational.tsx";
import { safeConsoleReturn } from "./consoleReturn.ts";

const SessionExpired = ({ returnTo }: { readonly returnTo: string | undefined }): ReactElement => {
  const client = useQueryClient();
  const { loginReturn } = useApiUseCases();
  const navigate = useNavigate();
  useEffect(() => {
    client.clear();
  }, [client]);
  const login = (): void | Promise<void> => {
    if (returnTo !== undefined) {
      loginReturn.save(returnTo);
    }
    return navigate("/login", { replace: true });
  };
  return <ConsoleErrorPresentational kind="session" onLogin={login} />;
};

export const ConsoleErrorContainer = (): ReactElement => {
  const { state }: { readonly state: unknown } = useLocation();
  if (typeof state === "object" && state !== null && "kind" in state) {
    if (state.kind === "session") {
      const returnTo = "returnTo" in state && state.returnTo;
      return <SessionExpired returnTo={safeConsoleReturn(returnTo)} />;
    }
    if (state.kind === "notfound" && "back" in state && state.back === "borrowers") {
      return (
        <ConsoleErrorPresentational
          backLabel="借り手の一覧へ"
          backTo="/lender/borrowers"
          detail="貸出が見つかりません。借り手の一覧から開き直してください。"
          kind="notfound"
        />
      );
    }
    if (state.kind === "forbidden") {
      return <ConsoleErrorPresentational backLabel="ホームへ" backTo="/" kind="forbidden" />;
    }
  }
  return <ConsoleErrorPresentational backLabel="ホームへ" backTo="/" kind="notfound" />;
};
