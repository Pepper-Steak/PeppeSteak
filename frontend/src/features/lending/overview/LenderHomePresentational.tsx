import type { ReactElement, ReactNode } from "react";
import { ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { type DataColumn, DataTable } from "../../../components/ui/DataTable/DataTable.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Columns, Row } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { UsageBar } from "../../../components/ui/UsageBar/UsageBar.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { hostStatusPresentation } from "../../compute/public.ts";
import { ActionListPresentational } from "../ActionListPresentational.tsx";
import type { ActionState } from "../overviewViewModel.ts";
import {
  type CapacityRow,
  type DeadlineRow,
  ignoreRetry,
  type OverviewState,
} from "../overviewViewModel.ts";

const deadlinesLabel = "借り手を見る";
const hostsLabel = "提供ホストを見る";
const actionsLabel = "要対応を見る";
const deadlineStatus = {
  active: { label: "貸出中", tone: "ok" },
  paused: { label: "一時停止中", tone: "off" },
  terminated: { label: "終了済み", tone: "off" },
  terminating: { label: "終了処理中", tone: "running" },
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

const deadlineColumns = (now: Date): readonly DataColumn<DeadlineRow>[] => [
  {
    cell: (row: DeadlineRow): ReactNode => <Text variant="strong">{row.borrower}</Text>,
    header: "借り手",
    key: "borrower",
  },
  {
    cell: (row: DeadlineRow): ReactNode => (
      <StatusPill label={deadlineStatus[row.status].label} tone={deadlineStatus[row.status].tone} />
    ),
    header: "状態",
    key: "status",
  },
  {
    cell: (row: DeadlineRow): ReactNode => (
      <DateTime kind="deadline" now={now} value={row.expiresAt} />
    ),
    header: "期限",
    key: "expiresAt",
  },
];

const deadlineKey = (row: DeadlineRow): string => row.id;

const Deadlines = ({
  entries,
  now,
}: {
  readonly entries: readonly DeadlineRow[];
  readonly now: Date;
}): ReactElement => (
  <DataTable
    caption="借り手の期限"
    columns={deadlineColumns(now)}
    rowKey={deadlineKey}
    rows={entries}
  />
);

const Hosts = ({ entries }: { readonly entries: readonly CapacityRow[] }): ReactElement => (
  <Columns>
    {entries.map((item) => (
      <Card key={item.id}>
        <Row align="between">
          <Text variant="strong">{item.name}</Text>
          <StatusPill {...hostStatusPresentation[item.status]} variant="plain" />
        </Row>
        <Columns width="compact">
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
        </Columns>
      </Card>
    ))}
  </Columns>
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
        actions={
          <ButtonLink to="/lender/actions" variant="text">
            {actionsLabel}
          </ButtonLink>
        }
        description={count}
        title="要対応"
      >
        <ActionListPresentational now={now} state={actions} />
      </Section>
      <Section
        actions={
          <ButtonLink to="/lender/borrowers" variant="text">
            {deadlinesLabel}
          </ButtonLink>
        }
        title="借り手の期限"
      >
        <OverviewList label="貸出" renderRows={renderDeadlines} state={deadlines} />
      </Section>
      <Section
        actions={
          <ButtonLink to="/lender/hosts" variant="text">
            {hostsLabel}
          </ButtonLink>
        }
        title="提供ホストの容量"
      >
        <OverviewList label="提供ホスト" renderRows={renderHosts} state={hosts} />
      </Section>
    </ConsolePagePresentational>
  );
};

export { LenderHomePresentational };
