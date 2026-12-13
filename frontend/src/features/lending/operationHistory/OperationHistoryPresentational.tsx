import type { ReactElement, ReactNode, SubmitEvent } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { type DataColumn, DataTable } from "../../../components/ui/DataTable/DataTable.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { Select, type SelectOption } from "../../../components/ui/Field/Select.tsx";
import {
  type ListEmpty,
  type ListError,
  ListState,
} from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { HistoryDetail, HistoryFilters, HistoryList, HistoryRow } from "./historyView.ts";

interface Props {
  readonly filters: HistoryFilters;
  readonly lendingOptions: readonly SelectOption[];
  readonly statusOptions: readonly SelectOption[];
  readonly kindOptions: readonly SelectOption[];
  readonly onLending: (value: string) => void;
  readonly onStatus: (value: string) => void;
  readonly onKind: (value: string) => void;
  readonly onFilter: () => void;
  readonly list: HistoryList;
  readonly detail?: HistoryDetail | undefined;
  readonly retryMessage?: string | undefined;
  readonly now: Date;
}

const retryLabel = "再試行";
const detailsLabel = "詳細";
const filterLabel = "絞り込む";
const rowId = (row: HistoryRow): string => row.id;
const emptyFiltered = {
  body: "条件を変えてもう一度絞り込めます。",
  title: "該当する処理はありません。",
};
const emptyAll = {
  body: "借り手を登録すると、ここに記録されます。",
  title: "まだ処理はありません",
};

const emptyCopy = (list: HistoryList): ListEmpty => {
  if (list.status === "empty" && list.isFiltered) {
    return emptyFiltered;
  }
  return emptyAll;
};

const idleError: ListError = { message: "", onRetry: () => undefined };

const RetryAction = ({ row }: { readonly row: HistoryRow }): ReactElement | undefined => {
  if (row.onRetry === undefined) {
    return undefined;
  }
  return (
    <Button busy={row.retryBusy} onClick={row.onRetry} size="compact">
      {retryLabel}
    </Button>
  );
};

const OptionalText = ({ value }: { readonly value: string | undefined }): ReactNode => {
  if (value !== undefined) {
    return <Text variant="muted">{value}</Text>;
  }
  return undefined;
};

const RetryError = ({ message }: { readonly message: string | undefined }): ReactNode => {
  if (message !== undefined) {
    return <Notice title={message} tone="error" />;
  }
  return undefined;
};

const columns = (now: Date): readonly DataColumn<HistoryRow>[] => [
  { cell: (row: HistoryRow): string => row.title, header: "種類", key: "kind" },
  { cell: (row: HistoryRow): string => row.lending, header: "貸出", key: "lending" },
  { cell: (row: HistoryRow): string => row.target, header: "対象", key: "target" },
  { cell: (row: HistoryRow): string => row.requester, header: "依頼者", key: "requester" },
  {
    cell: (row: HistoryRow): ReactElement => (
      <Stack gap="small">
        <StatusPill label={row.statusLabel} tone={row.statusTone} />
        <OptionalText value={row.failure} />
      </Stack>
    ),
    header: "状態",
    key: "status",
  },
  {
    cell: (row: HistoryRow): ReactElement => <DateTime now={now} value={row.updatedAt} />,
    header: "更新",
    key: "updatedAt",
  },
  {
    cell: (row: HistoryRow): ReactElement => (
      <Stack gap="small">
        <Button onClick={row.onDetail} size="compact" variant="text">
          {detailsLabel}
        </Button>
        <RetryAction row={row} />
      </Stack>
    ),
    header: "操作",
    key: "actions",
  },
];

const HistoryTable = ({
  list,
  now,
}: {
  readonly list: HistoryList;
  readonly now: Date;
}): ReactNode => {
  if (list.status !== "ready") {
    return undefined;
  }
  return <DataTable caption="処理履歴" columns={columns(now)} rowKey={rowId} rows={list.rows} />;
};

const DetailCard = ({
  detail,
}: {
  readonly detail: HistoryDetail | undefined;
}): ReactElement | undefined => {
  if (detail === undefined) {
    return undefined;
  }
  if (detail.status === "loading") {
    return <Notice title="詳細を取得中" tone="note" />;
  }
  if (detail.status === "error") {
    return <Notice title={detail.message} tone="error" />;
  }
  return (
    <Section title="処理の詳細">
      <Card>
        <Stack gap="small">
          {detail.identifiers.map((identifier) => (
            <Text key={identifier}>{identifier}</Text>
          ))}
          {detail.steps.map((step) => (
            <Text key={step}>{step}</Text>
          ))}
          <OptionalText value={detail.failure} />
        </Stack>
      </Card>
    </Section>
  );
};

export const OperationHistoryPresentational = (props: Props): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    props.onFilter();
  };
  const { list } = props;
  let error = idleError;
  if (list.status === "error") {
    error = { message: list.message, onRetry: list.onReload };
  }
  return (
    <Stack gap="large">
      <PageHeader title="処理履歴" />
      <form onSubmit={submit}>
        <Stack>
          <Field label="状態">
            <Select
              onChange={props.onStatus}
              options={props.statusOptions}
              value={props.filters.status}
            />
          </Field>
          <Field label="種類">
            <Select
              onChange={props.onKind}
              options={props.kindOptions}
              value={props.filters.kind}
            />
          </Field>
          <Field label="貸出">
            <Select
              onChange={props.onLending}
              options={props.lendingOptions}
              value={props.filters.lendingId}
            />
          </Field>
          <Button submit={true}>{filterLabel}</Button>
        </Stack>
      </form>
      <RetryError message={props.retryMessage} />
      <ListState
        empty={emptyCopy(list)}
        error={error}
        loadingLabel="処理履歴を取得中"
        status={list.status}
      >
        <HistoryTable list={list} now={props.now} />
      </ListState>
      <DetailCard detail={props.detail} />
    </Stack>
  );
};
