import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { type DataColumn, DataTable } from "../../../components/ui/DataTable/DataTable.tsx";
import { Row } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { roleText, routeText } from "./organizationLabels.ts";
import type {
  AdminAction,
  MemberActions,
  MemberRemoval,
  MemberRow,
  MemberTableProps,
  RemovalConfirmProps,
} from "./organizationTypes.ts";

const selfSuffix = "（あなた）";
const adminLabels: Readonly<Record<Exclude<AdminAction, "none">, string>> = {
  appoint: "管理者に指名",
  dismiss: "管理者を解除",
};
const removalLabels: Readonly<Record<Exclude<MemberRemoval, "none">, string>> = {
  exclude: "除外",
  remove: "外す",
};

const nameText = (row: MemberRow): string => {
  if (row.self) {
    return `${row.member.displayName}${selfSuffix}`;
  }
  return row.member.displayName;
};

const RoleCell = ({ row }: { readonly row: MemberRow }): ReactElement => {
  if (!row.member.active) {
    return <StatusPill label="所属が切れています" tone="off" />;
  }
  if (row.member.organizationAdminAssigned && !row.member.organizationAdmin) {
    return <StatusPill label="管理者権限なし" tone="warn" />;
  }
  return <StatusPill label={roleText(row.member)} tone="ok" />;
};

const AdminButton = ({
  row,
  actions,
}: {
  readonly row: MemberRow;
  readonly actions: MemberActions;
}): ReactElement | undefined => {
  const toggle = (): void => actions.onToggleAdmin(row);
  if (row.admin === "none") {
    return undefined;
  }
  return (
    <Button
      busy={actions.busyUserId === row.member.userId}
      onClick={toggle}
      size="compact"
      variant="text"
    >
      {adminLabels[row.admin]}
    </Button>
  );
};

const RemoveButton = ({
  row,
  actions,
}: {
  readonly row: MemberRow;
  readonly actions: MemberActions;
}): ReactElement | undefined => {
  const remove = (): void => actions.onRemove(row);
  if (row.removal === "none") {
    return undefined;
  }
  return (
    <Button
      aria-label={`${row.member.displayName} を${removalLabels[row.removal]}`}
      onClick={remove}
      size="compact"
      variant="danger-text"
    >
      {removalLabels[row.removal]}
    </Button>
  );
};

const baseColumns: readonly DataColumn<MemberRow>[] = [
  { cell: nameText, header: "名前", key: "name" },
  { cell: (row: MemberRow): string => routeText(row.member), header: "所属の経路", key: "routes" },
  { cell: (row: MemberRow): ReactElement => <RoleCell row={row} />, header: "役割", key: "role" },
];

const actionColumn = (actions: MemberActions): DataColumn<MemberRow> => ({
  align: "end",
  cell: (row: MemberRow): ReactElement => (
    <Row align="end">
      <AdminButton actions={actions} row={row} />
      <RemoveButton actions={actions} row={row} />
    </Row>
  ),
  header: "操作",
  key: "actions",
});

const memberKey = (row: MemberRow): string => row.member.userId;

const columnsFor = (actions: MemberActions | undefined): readonly DataColumn<MemberRow>[] => {
  if (actions === undefined) {
    return baseColumns;
  }
  return [...baseColumns, actionColumn(actions)];
};

const MemberTablePresentational = ({ caption, rows, actions }: MemberTableProps): ReactElement => (
  <DataTable caption={caption} columns={columnsFor(actions)} rowKey={memberKey} rows={rows} />
);

/** 外すのは確認、除外は名前の入力で確定する（ui-guidelines の確認の重さ）。 */
const MemberRemovalConfirm = ({
  row,
  organizationName,
  busy,
  onConfirm,
  onCancel,
}: RemovalConfirmProps): ReactElement => {
  const name = row.member.displayName;
  if (row.removal === "exclude") {
    return (
      <ConfirmPanel
        busy={busy}
        confirmLabel="除外する"
        facts={[
          { detail: "組織の VM の操作と、新しい SSH 接続", lost: true, term: "できなくなること" },
          {
            detail: "Workspace からの自動参加は止まります。個別に招待すると、再び加われます",
            term: "その後",
          },
        ]}
        onCancel={onCancel}
        onConfirm={onConfirm}
        requireName={name}
        title={`${name} を ${organizationName} から除外します`}
      />
    );
  }
  return (
    <ConfirmPanel
      busy={busy}
      confirmLabel="外す"
      facts={[
        { detail: "組織の VM の操作と、新しい SSH 接続", lost: true, term: "できなくなること" },
        { detail: "もう一度招待すれば加われます", term: "その後" },
      ]}
      onCancel={onCancel}
      onConfirm={onConfirm}
      title={`${name} を ${organizationName} から外しますか`}
    />
  );
};

export { MemberRemovalConfirm, MemberTablePresentational };
