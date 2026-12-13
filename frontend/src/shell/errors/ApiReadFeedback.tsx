import type { ReactElement } from "react";
import { ApiQueryError } from "../../api/apiErrors.ts";
import { Button } from "../../components/ui/Button/Button.tsx";
import { Notice } from "../../components/ui/Notice/Notice.tsx";
import { ApiErrorRedirect } from "./ApiErrorRedirect.tsx";
import { apiErrorRoute } from "./apiErrorRoute.ts";

const retryLabel = "再試行";

interface Props {
  readonly error?: Error;
  readonly errors?: readonly (Error | null | undefined)[];
  readonly onRetry: () => void;
  readonly title: string;
}

const isRoutableApiError = (candidate: Error): candidate is ApiQueryError =>
  candidate instanceof ApiQueryError && apiErrorRoute(candidate.failure, "/") !== undefined;

const selectError = (
  error: Error | undefined,
  errors: readonly (Error | null | undefined)[] | undefined,
): Error | undefined => {
  const candidates = [...(errors ?? []), error].filter(
    (candidate): candidate is Error => candidate instanceof Error,
  );
  return candidates.find(isRoutableApiError) ?? candidates[0];
};

export const ApiReadFeedback = ({ error, errors, onRetry, title }: Props): ReactElement => {
  const selectedError = selectError(error, errors);
  if (selectedError instanceof ApiQueryError && isRoutableApiError(selectedError)) {
    return <ApiErrorRedirect failure={selectedError.failure} />;
  }
  let message: string | undefined;
  if (selectedError instanceof ApiQueryError) {
    ({ message } = selectedError);
  }
  return (
    <Notice
      actions={
        <Button onClick={onRetry} variant="on-tint">
          {retryLabel}
        </Button>
      }
      title={title}
      tone="error"
    >
      {message}
    </Notice>
  );
};
