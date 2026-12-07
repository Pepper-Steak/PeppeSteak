import type { ReactElement } from "react";
import type { Operation } from "../../../application/operation/operation.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";
import { ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, CardRow, Section } from "../../ui/Card/Card.tsx";
import { Row } from "../../ui/Stack/Stack.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import { operationStatusLabel, operationStatusTone, operationTitle } from "../operationLabels.ts";

const visibleItems = 3;
const copy = {
  emptyOperations: "処理中の操作はありません。",
  emptyVms: "VM はまだありません。",
  history: "操作履歴を見る",
  seeAll: "すべて見る",
  vmCreate: "VM を作成",
  vmList: "VM",
} as const;

const instanceStatusLabel = (
  instance: ComputeInstance,
): "作成中" | "削除中" | "初回起動待ち" | "状態: 不明" | "稼働中" | "停止中" => {
  if (instance.lifecycle === "creating") {
    return "作成中";
  }
  if (instance.lifecycle === "deleting") {
    return "削除中";
  }
  if (instance.lifecycle === "awaiting_first_boot") {
    return "初回起動待ち";
  }
  return observedStatusLabel(instance.observedState);
};

const observedStatusLabel = (
  state: ComputeInstance["observedState"],
): "状態: 不明" | "稼働中" | "停止中" => {
  if (state === "unknown") {
    return "状態: 不明";
  }
  if (state === "running") {
    return "稼働中";
  }
  return "停止中";
};

const instanceStatusTone = (instance: ComputeInstance): "ok" | "off" | "running" | "warn" => {
  if (instance.lifecycle !== "ready") {
    return "running";
  }
  if (instance.observedState === "running") {
    return "ok";
  }
  if (instance.observedState === "stopped") {
    return "off";
  }
  return "warn";
};

const VmRow = ({ instance }: { readonly instance: ComputeInstance }): ReactElement => (
  <CardRow>
    <Row align="between">
      <ButtonLink to={`/borrower/vms/${encodeURIComponent(instance.id)}`} variant="text">
        {instance.name}
      </ButtonLink>
      <StatusPill label={instanceStatusLabel(instance)} tone={instanceStatusTone(instance)} />
    </Row>
  </CardRow>
);

const VmSection = ({
  instances,
}: {
  readonly instances: readonly ComputeInstance[];
}): ReactElement => {
  let content: ReactElement;
  if (instances.length === 0) {
    content = (
      <Card>
        <Text>{copy.emptyVms}</Text>
        <ButtonLink to="/borrower/vms/create">{copy.vmCreate}</ButtonLink>
      </Card>
    );
  } else {
    content = (
      <Card variant="list">
        {instances.slice(0, visibleItems).map((instance: ComputeInstance) => (
          <VmRow instance={instance} key={instance.id} />
        ))}
      </Card>
    );
  }
  return (
    <Section
      actions={<ButtonLink to="/borrower/vms">{copy.seeAll}</ButtonLink>}
      title={copy.vmList}
    >
      {content}
    </Section>
  );
};

const ActiveOperationRow = ({ operation }: { readonly operation: Operation }): ReactElement => (
  <CardRow>
    <Row align="between">
      <Text>{operationTitle(operation.kind)}</Text>
      <StatusPill
        label={operationStatusLabel(operation.status)}
        tone={operationStatusTone(operation.status)}
      />
    </Row>
  </CardRow>
);

const ActiveOperationsSection = ({
  operations,
}: {
  readonly operations: readonly Operation[];
}): ReactElement => {
  const active = operations
    .filter(
      (operation: Operation) => operation.status === "pending" || operation.status === "running",
    )
    .slice(0, visibleItems);
  let content: ReactElement;
  if (active.length === 0) {
    content = (
      <Card>
        <Text>{copy.emptyOperations}</Text>
      </Card>
    );
  } else {
    content = (
      <Card variant="list">
        {active.map((operation: Operation) => (
          <ActiveOperationRow key={operation.id} operation={operation} />
        ))}
      </Card>
    );
  }
  return (
    <Section
      actions={<ButtonLink to="/borrower/operations">{copy.history}</ButtonLink>}
      title="処理中の操作"
    >
      {content}
    </Section>
  );
};

export { ActiveOperationsSection, VmSection };
