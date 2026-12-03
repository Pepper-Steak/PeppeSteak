import type { ReactElement } from "react";
import { ApiErrorRedirect } from "../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../api/apiErrorRoute.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { Button } from "../ui/Button/Button.tsx";
import { Notice } from "../ui/Notice/Notice.tsx";

const retryLabel = "再試行";

interface Props {
  readonly error: Error;
  readonly onRetry: () => void;
  readonly title: string;
}

export const ApiReadFeedback = ({ error, onRetry, title }: Props): ReactElement => {
  let message: string | undefined;
  if (error instanceof ApiQueryError) {
    if (apiErrorRoute(error.failure, "/") !== undefined) {
      return <ApiErrorRedirect failure={error.failure} />;
    }
    ({ message } = error);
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
