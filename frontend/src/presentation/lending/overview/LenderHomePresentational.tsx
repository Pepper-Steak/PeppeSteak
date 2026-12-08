import type { ReactElement, ReactNode } from "react";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { DateTime } from "../../ui/DateTime/DateTime.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Row, Stack } from "../../ui/Stack/Stack.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import { UsageBar } from "../../ui/UsageBar/UsageBar.tsx";
import { ActionListPresentational } from "./ActionListPresentational.tsx";
import type { ActionState } from "./overviewViewModel.ts";
import {
  type CapacityRow,
  type DeadlineRow,
  ignoreRetry,
  type OverviewState,
} from "./overviewViewModel.ts";

const deadlinesLabel = "借り手を見る";
const hostsLabel = "提供ホストを見る";
const actionsLabel = "要対応を見る";
const deadlineLabels = {
  active: "貸出中",
  paused: "一時停止中",
  terminated: "終了済み",
  terminating: "終了処理中",
} as const;
const hostStatus = {
  maintenance: { label: "保守中", tone: "warn" },
  online: { label: "正常", tone: "ok" },
  unreachable: { label: "接続できません", tone: "error" },
} as const;

interface OverviewListProps<T> {
  readonly state: OverviewState<T>;
  readonly label: string;
  readonly renderRows: (rows: readonly T[]) => ReactNode;
}

const OverviewList = <T,>({ state, label, renderRows }: OverviewListProps<T>): ReactElement => {
  let onRetry = ignoreRetry;
  let content: ReactNode;
  if (state.status === "error") {
    ({ onRetry } = state);
  }
  if (state.status === "ready") {
    content = renderRows(state.entries);
  }
  return (
    <ListState
      empty={{ body: "登録されるとここに表示します。", title: `表示できる${label}はありません` }}
      error={{ message: `${label}を取得できませんでした`, onRetry }}
      loadingLabel={`${label}を確認中`}
      status={state.status}
    >
      {content}
    </ListState>
  );
};

const Deadlines = ({
  entries,
  now,
}: {
  readonly entries: readonly DeadlineRow[];
  readonly now: Date;
}): ReactElement => (
  <Stack>
    {entries.map((item) => (
      <Card key={item.id}>
        <Row align="between">
          <Text variant="strong">{item.borrower}</Text>
          <Text>{deadlineLabels[item.status]}</Text>
          <DateTime kind="deadline" now={now} value={item.expiresAt} />
        </Row>
      </Card>
    ))}
  </Stack>
);

const Hosts = ({ entries }: { readonly entries: readonly CapacityRow[] }): ReactElement => (
  <Stack>
    {entries.map((item) => (
      <Card key={item.id}>
        <Stack>
          <Row align="between">
            <Text variant="strong">{item.name}</Text>
            <StatusPill label={hostStatus[item.status].label} tone={hostStatus[item.status].tone} />
          </Row>
          <UsageBar
            label="vCPU"
            limit={item.capacity.cpuCores}
            unit="コア"
            used={item.allocated.cpuCores}
          />
          <UsageBar
            label="メモリ"
            limit={item.capacity.memoryMiB}
            unit="MiB"
            used={item.allocated.memoryMiB}
          />
          <UsageBar
            label="ディスク"
            limit={item.capacity.storageGiB}
            unit="GiB"
            used={item.allocated.storageGiB}
          />
        </Stack>
      </Card>
    ))}
  </Stack>
);

interface Props {
  readonly actions: ActionState;
  readonly deadlines: OverviewState<DeadlineRow>;
  readonly hosts: OverviewState<CapacityRow>;
  readonly now: Date;
}

const LenderHomePresentational = ({ actions, deadlines, hosts, now }: Props): ReactElement => {
  const renderDeadlines = (entries: readonly DeadlineRow[]): ReactElement => (
    <Deadlines entries={entries} now={now} />
  );
  const renderHosts = (entries: readonly CapacityRow[]): ReactElement => (
    <Hosts entries={entries} />
  );
  let count: string | undefined;
  if (actions.status === "ready") {
    count = `全 ${String(actions.count)} 件のうち、重要な順に上位 3 件まで表示します。`;
  }
  return (
    <ConsolePagePresentational title="貸し手のホーム">
      <Section
        actions={<ButtonLink to="/lender/actions">{actionsLabel}</ButtonLink>}
        description={count}
        title="要対応"
      >
        <ActionListPresentational now={now} state={actions} />
      </Section>
      <Section
        actions={<ButtonLink to="/lender/borrowers">{deadlinesLabel}</ButtonLink>}
        title="借り手の期限"
      >
        <OverviewList label="貸出" renderRows={renderDeadlines} state={deadlines} />
      </Section>
      <Section
        actions={<ButtonLink to="/lender/hosts">{hostsLabel}</ButtonLink>}
        title="提供ホストの容量"
      >
        <OverviewList label="提供ホスト" renderRows={renderHosts} state={hosts} />
      </Section>
    </ConsolePagePresentational>
  );
};

export { LenderHomePresentational };
