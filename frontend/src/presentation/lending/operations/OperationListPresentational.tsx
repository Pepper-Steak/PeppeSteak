import type { ReactElement } from "react";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Button, ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, CardRow } from "../../ui/Card/Card.tsx";
import { DateTime } from "../../ui/DateTime/DateTime.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { Row, Stack } from "../../ui/Stack/Stack.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import type { StepState } from "../../ui/Stepper/Stepper.tsx";
import { Stepper } from "../../ui/Stepper/Stepper.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import {
  operationStatusLabel,
  operationStatusTone,
  operationStepLabel,
  operationTargetLabel,
  operationTitle,
} from "../operationLabels.ts";
import type { CopyFeedback, OperationListItem } from "./operationListTypes.ts";

const copy = {
  copyFailed: "情報をコピーできませんでした。操作 ID を相談先に伝えてください。",
  copySuccess: "相談用の情報をコピーしました。",
  copyTitle: "相談用にコピー",
  emptyBody: "VM の作成や電源操作の進み具合をここで確認できます。",
  emptyTitle: "操作履歴はありません。",
  failureSuffix: "で停止しました。",
  loading: "操作履歴を読み込んでいます",
  noOwner: "表示できる持ち主がありません。",
  productOperation: "製品による操作",
  retry: "再試行",
  start: "開始:",
  target: "対象:",
  title: "操作履歴",
  unknownViewer: "ほかの利用者が依頼",
  viewer: "自分が依頼",
  waiting: "所要時間の目安: 1〜2 分",
} as const;

interface RowProps {
  readonly operation: OperationListItem;
  readonly now: Date;
  readonly viewerId: string;
  readonly retrying: boolean;
  readonly retryError: string | undefined;
  readonly onRetry: (operationId: string) => void;
  readonly onCopy: (operationId: string) => void;
}

const stepState = (operation: OperationListItem, index: number): StepState => {
  const step = operation.steps[index];
  if (step === undefined) {
    return "later";
  }
  if (step.status === "succeeded") {
    return "done";
  }
  if (step.status === "running" || (step.status === "failed" && operation.status === "failed")) {
    return "now";
  }
  return "later";
};

const requestedByLabel = (
  operation: OperationListItem,
  viewerId: string,
): "製品による操作" | "自分が依頼" | "ほかの利用者が依頼" => {
  if (operation.requestedBy === null || operation.requestedBy === undefined) {
    return copy.productOperation;
  }
  if (operation.requestedBy === viewerId) {
    return copy.viewer;
  }
  return copy.unknownViewer;
};

const failureSummary = (operation: OperationListItem): string | undefined => {
  if (operation.failure === undefined) {
    return undefined;
  }
  return `${operationStepLabel(operation.failure.step)} ${copy.failureSuffix}`;
};

const OperationTarget = ({
  operation,
}: {
  readonly operation: OperationListItem;
}): ReactElement => {
  if (operation.target.type === "instance" && operation.kind !== "delete_instance") {
    const detailUrl = `/borrower/vms/${encodeURIComponent(operation.target.id)}`;
    return (
      <ButtonLink to={detailUrl} variant="text">
        {`VM（${operation.target.id}）`}
      </ButtonLink>
    );
  }
  return <Text>{`${operationTargetLabel(operation.target.type)}（${operation.target.id}）`}</Text>;
};

const OperationRetryButton = ({
  operation,
  busy,
  onRetry,
}: {
  readonly operation: OperationListItem;
  readonly busy: boolean;
  readonly onRetry: (operationId: string) => void;
}): ReactElement | undefined => {
  if (!operation.canRetry) {
    return undefined;
  }
  const retry = (): void => onRetry(operation.id);
  return (
    <Button busy={busy} onClick={retry} variant="secondary">
      {copy.retry}
    </Button>
  );
};

const OperationStepList = ({
  operation,
}: {
  readonly operation: OperationListItem;
}): ReactElement | undefined => {
  if (operation.steps.length === 0) {
    return undefined;
  }
  return (
    <Stepper
      label={`${operationTitle(operation.kind)}の段階`}
      steps={operation.steps.map((step: OperationListItem["steps"][number], index: number) => ({
        label: operationStepLabel(step.name),
        state: stepState(operation, index),
      }))}
    />
  );
};

const OperationTime = ({
  operation,
  now,
}: {
  readonly operation: OperationListItem;
  readonly now: Date;
}): ReactElement => (
  <Text>
    {`${copy.start} `}
    <DateTime now={now} value={new globalThis.Date(operation.createdAt)} />
  </Text>
);

const OperationRowNotices = ({
  operation,
  retryError,
}: {
  readonly operation: OperationListItem;
  readonly retryError: string | undefined;
}): ReactElement => {
  let waitingNotice: ReactElement | undefined;
  if (operation.status === "pending" || operation.status === "running") {
    waitingNotice = <Text>{copy.waiting}</Text>;
  }
  let failureNotice: ReactElement | undefined;
  if (operation.failure !== undefined) {
    failureNotice = (
      <Notice title={failureSummary(operation) ?? ""} tone="error">
        {operation.failure.code}
      </Notice>
    );
  }
  let retryErrorNotice: ReactElement | undefined;
  if (retryError !== undefined) {
    retryErrorNotice = <Notice title={retryError} tone="error" />;
  }
  return (
    <>
      {waitingNotice}
      <OperationStepList operation={operation} />
      {failureNotice}
      {retryErrorNotice}
    </>
  );
};

const OperationRowActions = ({
  operation,
  retrying,
  onRetry,
  onCopy,
}: {
  readonly operation: OperationListItem;
  readonly retrying: boolean;
  readonly onRetry: (operationId: string) => void;
  readonly onCopy: (operationId: string) => void;
}): ReactElement => {
  const onCopyCurrent = (): void => onCopy(operation.id);
  return (
    <Row>
      <OperationRetryButton busy={retrying} onRetry={onRetry} operation={operation} />
      <Button onClick={onCopyCurrent} variant="text">
        {copy.copyTitle}
      </Button>
    </Row>
  );
};

const OperationRow = ({
  operation,
  now,
  viewerId,
  retrying,
  retryError,
  onRetry,
  onCopy,
}: RowProps): ReactElement => (
  <CardRow>
    <Stack>
      <Row align="between">
        <Text variant="strong">{operationTitle(operation.kind)}</Text>
        <StatusPill
          label={operationStatusLabel(operation.status)}
          tone={operationStatusTone(operation.status)}
        />
      </Row>
      <Text>{requestedByLabel(operation, viewerId)}</Text>
      <Text>
        {`${copy.target} `}
        <OperationTarget operation={operation} />
      </Text>
      <OperationTime now={now} operation={operation} />
      <OperationRowNotices operation={operation} retryError={retryError} />
      <OperationRowActions
        onCopy={onCopy}
        onRetry={onRetry}
        operation={operation}
        retrying={retrying}
      />
    </Stack>
  </CardRow>
);

type Props =
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | { readonly state: "no-owner"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly message: string;
      readonly errors: readonly (Error | null | undefined)[];
      readonly onRetry: () => void;
    }
  | {
      readonly state: "ready";
      readonly ownerLabel: string | undefined;
      readonly operations: readonly OperationListItem[];
      readonly now: Date;
      readonly viewerId: string;
      readonly retryingId: string | undefined;
      readonly retryError: { readonly operationId: string; readonly message: string } | undefined;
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
            <OperationRow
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
  if (props.state === "no-owner") {
    return <Notice title={copy.noOwner} tone="note" />;
  }
  if (props.state === "error") {
    return <ApiReadFeedback errors={props.errors} onRetry={props.onRetry} title={props.message} />;
  }
  return <ReadyBody {...props} />;
};

export const OperationListPresentational = (props: Props): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.title}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
