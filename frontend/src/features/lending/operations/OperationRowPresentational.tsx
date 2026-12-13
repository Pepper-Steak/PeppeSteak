import type { ReactElement } from "react";
import { Button, ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { CardRow } from "../../../components/ui/Card/Card.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import type { StepState } from "../../../components/ui/Stepper/Stepper.tsx";
import { Stepper } from "../../../components/ui/Stepper/Stepper.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { isOperationInProgress } from "../../operation/public.ts";
import {
  operationStatusLabel,
  operationStatusTone,
  operationStepLabel,
  operationTargetLabel,
  operationTitle,
} from "../operationLabels.ts";
import type { OperationListItem } from "./operationListTypes.ts";

const copy = {
  copyTitle: "相談用にコピー",
  failureSuffix: "で停止しました。",
  productOperation: "製品による操作",
  retry: "再試行",
  start: "開始:",
  target: "対象:",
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
  if (operation.requestedBy === undefined) {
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
  if (isOperationInProgress(operation)) {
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

const OperationRowPresentational = ({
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

export { OperationRowPresentational };
