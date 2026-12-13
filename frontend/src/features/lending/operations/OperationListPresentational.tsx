import type { ReactElement } from "react";
import { Card } from "../../../components/ui/Card/Card.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { OperationRowPresentational } from "./OperationRowPresentational.tsx";
import type { CopyFeedback, OperationListItem, RetryFailure } from "./operationListTypes.ts";

const copy = {
  emptyBody: "VM の作成や電源操作の進み具合をここで確認できます。",
  emptyTitle: "操作履歴はありません。",
  loading: "操作履歴を読み込んでいます",
  title: "操作履歴",
} as const;

type Props =
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly feedback: ReactElement;
    }
  | {
      readonly state: "ready";
      readonly ownerLabel: string | undefined;
      readonly operations: readonly OperationListItem[];
      readonly now: Date;
      readonly viewerId: string;
      readonly retryingId: string | undefined;
      readonly retryError: RetryFailure | undefined;
      readonly copyFeedback: CopyFeedback | undefined;
      readonly onRetry: (operationId: string) => void;
      readonly onCopy: (operationId: string) => void;
      readonly onReload: () => void;
    };

const CopyNotice = ({
  feedback,
}: {
  readonly feedback: CopyFeedback | undefined;
}): ReactElement | undefined => {
  if (feedback === undefined) {
    return undefined;
  }
  return <Notice title={feedback.message} tone={feedback.tone} />;
};

const ReadyBody = (props: Extract<Props, { readonly state: "ready" }>): ReactElement => {
  let listStatus: "empty" | "ready" = "ready";
  if (props.operations.length === 0) {
    listStatus = "empty";
  }
  return (
    <Stack gap="large">
      <CopyNotice feedback={props.copyFeedback} />
      <ListState
        empty={{ body: copy.emptyBody, title: copy.emptyTitle }}
        error={{ message: "操作履歴を取得できませんでした。", onRetry: props.onReload }}
        loadingLabel={copy.loading}
        status={listStatus}
      >
        <Card variant="list">
          {props.operations.map((operation: OperationListItem) => (
            <OperationRowPresentational
              key={operation.id}
              now={props.now}
              onCopy={props.onCopy}
              onRetry={props.onRetry}
              operation={operation}
              retryError={getRetryError(operation, props)}
              retrying={props.retryingId === operation.id}
              viewerId={props.viewerId}
            />
          ))}
        </Card>
      </ListState>
    </Stack>
  );
};

const getRetryError = (
  operation: OperationListItem,
  props: Extract<Props, { readonly state: "ready" }>,
): string | undefined => {
  if (props.retryError?.operationId !== operation.id) {
    return undefined;
  }
  return props.retryError.message;
};

const ScreenBody = (props: Props): ReactElement => {
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "error") {
    return props.feedback;
  }
  return <ReadyBody {...props} />;
};

export const OperationListPresentational = (props: Props): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.title}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
