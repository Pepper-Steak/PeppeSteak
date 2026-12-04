import { useMutation } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { useLocation } from "react-router";
import { ApiErrorRedirect } from "../presentation/api/ApiErrorRedirect.tsx";
import {
  ApiQueryError,
  fieldErrorMessages,
  unwrapApiResult,
} from "../presentation/api/apiErrors.ts";
import { useApiUseCases } from "../presentation/app/apiUseCasesContext.ts";
import { useSshKeys } from "../presentation/identity/sshKeys/useSshKeys.ts";

const registerLabel = "登録";

export const ExampleContainer = (): ReactElement | undefined => {
  const { data, error } = useSshKeys("viewer-1");
  if (error instanceof ApiQueryError) {
    return <ApiErrorRedirect failure={error.failure} />;
  }
  return <p>{data?.map(({ name }) => name).join(" ") ?? "読み込み中"}</p>;
};

export const RegisterContainer = (): ReactElement => {
  const { sshKeys } = useApiUseCases();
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
