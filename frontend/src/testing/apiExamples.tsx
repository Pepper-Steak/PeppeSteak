import { useMutation } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { useLocation } from "react-router";
import { ApiQueryError, fieldErrorMessages, unwrapApiResult } from "../api/apiErrors.ts";
import { sshKeys } from "../api/identity.ts";
import { useSshKeys } from "../features/identity/sshKeys/useSshKeys.ts";
import { ApiErrorRedirect } from "../shell/errors/ApiErrorRedirect.tsx";

const registerLabel = "登録";

export const ExampleContainer = (): ReactElement | undefined => {
  const { data, error } = useSshKeys("viewer-1");
  if (error instanceof ApiQueryError) {
    return <ApiErrorRedirect failure={error.failure} />;
  }
  return <p>{data?.map(({ name }) => name).join(" ") ?? "読み込み中"}</p>;
};

export const RegisterContainer = (): ReactElement => {
  const { error, mutate } = useMutation({
    mutationFn: async () =>
      unwrapApiResult(await sshKeys.register({ name: "開発用", publicKey: "invalid" })),
  });
  const register = (): void => mutate();
  let errors: ReactElement | undefined;
  if (error instanceof ApiQueryError) {
    errors = (
      <>
        <p>{error.message}</p>
        <p>{fieldErrorMessages(error.failure, "publicKey").join(" ")}</p>
      </>
    );
  }
  return (
    <>
      <button onClick={register} type="button">
        {registerLabel}
      </button>
      {errors}
    </>
  );
};

export const Login = (): ReactElement => {
  const { state } = useLocation();
  return <p>{state.returnTo}</p>;
};

export const ErrorDestination = (): ReactElement => {
  const { state } = useLocation();
  return <p>{state.kind}</p>;
};
