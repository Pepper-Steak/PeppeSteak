import type { ReactElement } from "react";
import { Button } from "../../ui/Button/Button.tsx";
import { type DataColumn, DataTable } from "../../ui/DataTable/DataTable.tsx";
import { DateTime } from "../../ui/DateTime/DateTime.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { UsageBar } from "../../ui/UsageBar/UsageBar.tsx";
import type { BorrowerListProps, Resource, Row } from "./borrowersProps.ts";

const empty = {
  body: "貸出を作成するまで、ここには何も表示されません。",
  title: "貸出はありません。",
};
const blankError = { message: "", onRetry: (): void => undefined };
const heading = "借り手を読み込み中";

const resourceColumn = (key: Resource, header: string, unit: string): DataColumn<Row> => ({
  align: "end",
  cell: (row: Row): ReactElement => (
    <UsageBar label={header} limit={row.usage[key].limit} unit={unit} used={row.usage[key].used} />
  ),
  header,
  key,
});

const columnsFor = (now: Date, onOpen: (id: string) => void): readonly DataColumn<Row>[] => [
  { cell: (row: Row): string => row.name, header: "借り手", key: "name" },
  {
    cell: ({ status }: Row): ReactElement => <StatusPill label={status.label} tone={status.tone} />,
    header: "状態",
    key: "status",
  },
  {
    cell: ({ deadline }: Row): ReactElement => (
      <DateTime kind="deadline" now={now} value={deadline} />
    ),
    header: "期限",
    key: "deadline",
  },
  resourceColumn("cpu", "vCPU", ""),
  // biome-ignore lint/security/noSecrets: 数値の列見出し。
  resourceColumn("memory", "メモリ（GiB）", "GiB"),
  // biome-ignore lint/security/noSecrets: 数値の列見出し。
  resourceColumn("disk", "ディスク（GiB）", "GiB"),
  resourceColumn("vms", "VM（台）", "台"),
  resourceColumn("names", "公開名（件）", "件"),
  {
    cell: ({ id, name }: Row): ReactElement => {
      const open = (): void => onOpen(id);
      return <Button onClick={open} variant="secondary">{`${name} の設定`}</Button>;
    },
    header: "操作",
    key: "actions",
  },
];

const rowKey = ({ id }: Row): string => id;

const Table = ({ list, now }: BorrowerListProps): ReactElement | undefined => {
  if (list.kind !== "ready") {
    return undefined;
  }
  return (
    <DataTable
      caption="借り手の貸出状況"
      columns={columnsFor(now, list.onOpen)}
      rowKey={rowKey}
      rows={list.rows}
    />
  );
};

const LenderBorrowersPresentational = ({ list, now }: BorrowerListProps): ReactElement => {
  let error = blankError;
  if (list.kind === "error") {
    error = list;
  }
  return (
    <ListState empty={empty} error={error} loadingLabel={heading} status={list.kind}>
      <Table list={list} now={now} />
    </ListState>
  );
};

export { LenderBorrowersPresentational };
