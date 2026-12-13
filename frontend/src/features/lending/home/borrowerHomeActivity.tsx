import type { ReactElement } from "react";
import { ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Card, CardRow, Section } from "../../../components/ui/Card/Card.tsx";
import { Row } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { ComputeInstance } from "../../compute/public.ts";
import { instanceStatusLabel, instanceStatusTone } from "../../compute/public.ts";
import type { Operation } from "../../operation/public.ts";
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
      actions={
        <ButtonLink to="/borrower/vms" variant="text">
          {copy.seeAll}
        </ButtonLink>
      }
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
      actions={
        <ButtonLink to="/borrower/operations" variant="text">
          {copy.history}
        </ButtonLink>
      }
      title="処理中の操作"
    >
      {content}
    </Section>
  );
};

export { ActiveOperationsSection, VmSection };
