import type { ReactElement } from "react";
import { Button } from "../../ui/Button/Button.tsx";
import { Card, CardRow, Section } from "../../ui/Card/Card.tsx";
import { Row } from "../../ui/Stack/Stack.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import type { InstancesProps } from "./borrowersProps.ts";

const emptyLabel = "VM はありません。";
const BorrowerInstancesPresentational = ({
  busy,
  onDelete,
  rows,
}: InstancesProps): ReactElement => {
  if (rows.length === 0) {
    return <Text>{emptyLabel}</Text>;
  }
  return (
    <Section title="VM とディスク">
      <Card variant="list">
        {rows.map((row) => {
          const remove = (): void => onDelete(row.id);
          return (
            <CardRow key={row.id}>
              <Row align="between">
                <Text>{row.name}</Text>
                <StatusPill label={row.power.label} tone={row.power.tone} />
                {row.canDelete === true && (
                  <Button disabled={busy} onClick={remove} variant="danger-text">
                    {`${row.name} のディスクを削除`}
                  </Button>
                )}
              </Row>
            </CardRow>
          );
        })}
      </Card>
    </Section>
  );
};

export { BorrowerInstancesPresentational };
