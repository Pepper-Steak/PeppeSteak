import type { ReactElement } from "react";
import { ButtonLink } from "../../components/ui/Button/Button.tsx";
import { Card, CardRow } from "../../components/ui/Card/Card.tsx";
import { DateTime } from "../../components/ui/DateTime/DateTime.tsx";
import { ListState } from "../../components/ui/ListState/ListState.tsx";
import { Row, Stack } from "../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../components/ui/StatusPill/StatusPill.tsx";
import { Text } from "../../components/ui/Text/Text.tsx";
import { type ActionRow, type ActionState, ignoreRetry } from "./overviewViewModel.ts";

const empty = {
  body: "自動で直らない問題があると、ここに表示します。",
  title: "要対応はありません",
};

const ActionTone = ({ isAbnormal }: { readonly isAbnormal: boolean }): ReactElement => {
  if (isAbnormal) {
    return <StatusPill label="異常" tone="error" variant="plain" />;
  }
  return <StatusPill label="注意" tone="warn" variant="plain" />;
};

const Destination = ({ item }: { readonly item: ActionRow }): ReactElement | undefined => {
  if (item.destination === undefined) {
    return undefined;
  }
  return (
    <ButtonLink to={item.destination.to} variant="text">
      {item.destination.label}
    </ButtonLink>
  );
};

const Details = ({ item }: { readonly item: ActionRow }): ReactElement | undefined => {
  if (item.details === undefined) {
    return undefined;
  }
  return <Text variant="small">{item.details}</Text>;
};

/** 1件を1行に出す。状態の丸と文字、何が起きたか、対象と検知の日時、対応先の順。 */
const ActionEntry = ({
  item,
  now,
}: {
  readonly item: ActionRow;
  readonly now: Date;
}): ReactElement => (
  <CardRow>
    <Row align="between">
      <Row>
        <ActionTone isAbnormal={item.isAbnormal} />
        <Stack gap="small">
          <Text variant="strong">{item.summary}</Text>
          <Row>
            <Text variant="muted">{item.target}</Text>
            <Text variant="muted">
              <DateTime now={now} value={item.detectedAt} />
            </Text>
          </Row>
          <Details item={item} />
        </Stack>
      </Row>
      <Destination item={item} />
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
