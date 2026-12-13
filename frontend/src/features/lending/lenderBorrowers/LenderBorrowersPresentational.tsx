import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { type DataColumn, DataTable } from "../../../components/ui/DataTable/DataTable.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { UsageBar } from "../../../components/ui/UsageBar/UsageBar.tsx";
import type { BorrowerListProps, Resource, Row } from "./borrowersProps.ts";

const empty = {
  body: "右上の「借り手を登録」から追加します。",
  title: "借り手はまだいません",
};
const blankError = { message: "", onRetry: (): void => undefined };
const heading = "借り手を読み込み中";
const settingsLabel = "設定";

const resourceColumn = (key: Resource, header: string, unit: string): DataColumn<Row> => ({
  align: "end",
  cell: (row: Row): ReactElement => (
    <UsageBar
      compact={true}
      label={header}
      limit={row.usage[key].limit}
      unit={unit}
      used={row.usage[key].used}
    />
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
      return (
        <Button
          aria-label={`${name} の設定`}
          onClick={open}
          shouldWrapLabel={false}
          variant="secondary"
        >
          {settingsLabel}
        </Button>
      );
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
      density="compact"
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
