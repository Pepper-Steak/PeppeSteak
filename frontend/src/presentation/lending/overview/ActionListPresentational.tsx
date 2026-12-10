import type { ReactElement } from "react";
import { ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, CardRow } from "../../ui/Card/Card.tsx";
import { DateTime } from "../../ui/DateTime/DateTime.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Row, Stack } from "../../ui/Stack/Stack.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import { type ActionRow, type ActionState, ignoreRetry } from "./overviewViewModel.ts";

const empty = {
  body: "自動で直らない問題があると、ここに表示します。",
  title: "要対応はありません",
};

const ActionTone = ({ isAbnormal }: { readonly isAbnormal: boolean }): ReactElement => {
  if (isAbnormal) {
    return <StatusPill label="異常" tone="error" />;
  }
  return <StatusPill label="注意" tone="warn" />;
};

const ActionEntry = ({
  item,
  now,
}: {
  readonly item: ActionRow;
  readonly now: Date;
}): ReactElement => (
  <CardRow>
    <Row align="between">
      <Stack gap="small">
        <Text variant="strong">{item.summary}</Text>
        <Text variant="muted">{item.target}</Text>
        <DateTime now={now} value={item.detectedAt} />
        {item.details !== undefined && <Text>{item.details}</Text>}
      </Stack>
      <Stack gap="small">
        <ActionTone isAbnormal={item.isAbnormal} />
        {item.destination !== undefined && (
          <ButtonLink size="compact" to={item.destination.to}>
            {item.destination.label}
          </ButtonLink>
        )}
      </Stack>
    </Row>
  </CardRow>
);

const ActionListPresentational = ({
  state,
  now,
}: {
  readonly state: ActionState;
  readonly now: Date;
}): ReactElement => {
  let onRetry = ignoreRetry;
  let content: ReactElement | undefined;
  if (state.status === "error") {
    ({ onRetry } = state);
  }
  if (state.status === "ready") {
    content = (
      <Card variant="list">
        {state.entries.map((item) => (
          <ActionEntry item={item} key={item.id} now={now} />
        ))}
      </Card>
    );
  }
  return (
    <ListState
      empty={empty}
      error={{ message: "要対応を取得できませんでした", onRetry }}
      loadingLabel="要対応を確認中"
      status={state.status}
    >
      {content}
    </ListState>
  );
};

export { ActionListPresentational };
