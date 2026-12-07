import type { ReactElement } from "react";
import { ApiErrorRedirect } from "../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../api/apiErrorRoute.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { Button } from "../ui/Button/Button.tsx";
import { Notice } from "../ui/Notice/Notice.tsx";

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
