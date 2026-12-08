import type { ReactElement } from "react";
import { Button } from "../../ui/Button/Button.tsx";
import { Card, CardRow } from "../../ui/Card/Card.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Row, Stack } from "../../ui/Stack/Stack.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import type { BorrowerListProps } from "./borrowersProps.ts";

const empty = {
  body: "貸出を作成するまで、ここには何も表示されません。",
  title: "貸出はありません。",
};
const blankError = { message: "", onRetry: (): void => undefined };
const heading = "借り手を読み込み中";

const Table = ({ list }: BorrowerListProps): ReactElement | undefined => {
  if (list.kind !== "ready") {
    return undefined;
  }
  return (
    <Card variant="list">
      {list.rows.map((item) => {
        const open = (): void => list.onOpen(item.id);
        return (
          <CardRow key={item.id}>
            <Row align="between">
              <Stack gap="small">
                <Text variant="strong">{item.name}</Text>
                <Text>{`${item.status} / 期限: ${item.deadline}`}</Text>
                <Text variant="muted">{item.usage}</Text>
              </Stack>
              <Button onClick={open} variant="secondary">
                {`${item.name} の設定`}
              </Button>
            </Row>
          </CardRow>
        );
      })}
    </Card>
  );
};

const LenderBorrowersPresentational = ({ list }: BorrowerListProps): ReactElement => {
  let error = blankError;
  if (list.kind === "error") {
    error = list;
  }
  return (
    <ListState empty={empty} error={error} loadingLabel={heading} status={list.kind}>
      <Table list={list} />
    </ListState>
  );
};

export { LenderBorrowersPresentational };
