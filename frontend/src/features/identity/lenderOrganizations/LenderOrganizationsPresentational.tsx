// biome-ignore-all lint/security/noSecrets: 画面に出す文言で、秘密情報ではない。
import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Section } from "../../../components/ui/Card/Card.tsx";
import { type DataColumn, DataTable } from "../../../components/ui/DataTable/DataTable.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { googleText, kindText, memberCountText } from "../organizations/organizationLabels.ts";
import {
  ConversionPanelPresentational,
  InstallationsPresentational,
} from "./githubPresentational.tsx";
import type {
  LenderOrganizationsProps,
  LenderPanel,
  Organization,
  OrganizationRow,
  OutcomeNotice,
} from "./lenderOrganizationTypes.ts";
import { itemsOf, listProps } from "./listHelpers.ts";
import {
  SettingsPanelPresentational,
  TermsPanelPresentational,
} from "./TermsPanelPresentational.tsx";

const pageTitle = "組織";
const applicationsEmpty = {
  body: "組織の申請が届くと、ここに出ます。",
  title: "承認を待つ申請はありません",
};
const organizationsEmpty = {
  body: "申請を承認するか、GitHub の Org から組織を作ると、ここに出ます。",
  title: "組織はありません",
};
const reviewLabel = "承認を検討";
const lendLabel = "貸出を付ける";
const convertLabel = "GitHub の Org 連携に切り替える";

const Outcome = ({ outcome }: { readonly outcome: OutcomeNotice }): ReactElement | undefined => {
  switch (outcome.kind) {
    case "lent":
      return <Notice title={`${outcome.name} を承認し、貸出を付けました`} tone="success" />;
    case "lendingAttached":
      return <Notice title={`${outcome.name} に貸出を付けました`} tone="success" />;
    case "rejected":
      return <Notice title={`${outcome.name} の申請を却下しました`} tone="success" />;
    case "created":
      return (
        <Notice title={`${outcome.name} を作りました。続けて貸出を付けてください`} tone="success" />
      );
    case "settingsSaved":
      return <Notice title={`${outcome.name} の参加設定を保存しました`} tone="success" />;
    case "converted":
      return (
        <Notice title={`${outcome.name} を GitHub の Org 連携に切り替えました`} tone="success" />
      );
    case "lendingFailed":
      return (
        <Notice title={`${outcome.name} は承認しましたが、貸出を付けられませんでした`} tone="error">
          {`${outcome.message} 組織の一覧の「貸出を付ける」から付け直してください。`}
        </Notice>
      );
    default:
      return undefined;
  }
};

const applicationColumns = (
  props: LenderOrganizationsProps,
): readonly DataColumn<Organization>[] => [
  { cell: (row: Organization): string => row.name, header: "組織", key: "name" },
  { cell: (row: Organization): string => row.purpose ?? "", header: "目的", key: "purpose" },
  {
    cell: (row: Organization): string => googleText(row.googleAccounts),
    header: "Google の扱い（希望）",
    key: "google",
  },
  {
    cell: (row: Organization): ReactElement => (
      <DateTime now={props.now} value={new Date(row.createdAt)} />
    ),
    header: "申請",
    key: "created",
  },
  {
    align: "end",
    cell: (row: Organization): ReactElement => <ReviewButton organization={row} props={props} />,
    header: "操作",
    key: "action",
  },
];

const ReviewButton = ({
  organization,
  props,
}: {
  readonly organization: Organization;
  readonly props: LenderOrganizationsProps;
}): ReactElement => {
  const review = (): void => props.onReview(organization);
  return (
    <Button onClick={review} size="compact" variant="text">
      {reviewLabel}
    </Button>
  );
};

const StateCell = ({ row }: { readonly row: OrganizationRow }): ReactElement => {
  switch (row.lendingStatus) {
    case "active":
      return <StatusPill label="貸出中" tone="ok" />;
    case "paused":
      return <StatusPill label="一時停止中" tone="warn" />;
    case "terminating":
      return <StatusPill label="終了処理中" tone="warn" />;
    default:
      return <StatusPill label="貸出なし" tone="warn" />;
  }
};

const OrganizationActions = ({
  row,
  props,
}: {
  readonly row: OrganizationRow;
  readonly props: LenderOrganizationsProps;
}): ReactElement => {
  const lend = (): void => props.onLend(row.organization);
  const convert = (): void => props.onConvert(row.organization);
  const settings = (): void => props.onSettings(row.organization);
  return (
    <Row align="end">
      <LendButton onClick={lend} row={row} />
      <SettingsButton onClick={settings} row={row} />
      <ConvertButton onClick={convert} row={row} />
    </Row>
  );
};

const LendButton = ({
  row,
  onClick,
}: {
  readonly row: OrganizationRow;
  readonly onClick: () => void;
}): ReactElement | undefined => {
  if (row.lendingStatus !== undefined) {
    return undefined;
  }
  return (
    <Button onClick={onClick} size="compact" variant="text">
      {lendLabel}
    </Button>
  );
};

const settingsLabel = "参加設定を変える";
const SettingsButton = ({
  row,
  onClick,
}: {
  readonly row: OrganizationRow;
  readonly onClick: () => void;
}): ReactElement | undefined => {
  if (row.organization.kind !== "invitation") {
    return undefined;
  }
  return (
    <Button onClick={onClick} size="compact" variant="text">
      {settingsLabel}
    </Button>
  );
};

const ConvertButton = ({
  row,
  onClick,
}: {
  readonly row: OrganizationRow;
  readonly onClick: () => void;
}): ReactElement | undefined => {
  if (row.organization.kind !== "invitation") {
    return undefined;
  }
  return (
    <Button onClick={onClick} size="compact" variant="text">
      {convertLabel}
    </Button>
  );
};

const organizationColumns = (
  props: LenderOrganizationsProps,
): readonly DataColumn<OrganizationRow>[] => [
  { cell: (row: OrganizationRow): string => row.organization.name, header: "組織", key: "name" },
  {
    cell: (row: OrganizationRow): string => kindText(row.organization.kind),
    header: "種類",
    key: "kind",
  },
  {
    align: "end",
    cell: (row: OrganizationRow): string => memberCountText(row.organization.memberCount),
    header: "人数",
    key: "members",
  },
  {
    cell: (row: OrganizationRow): ReactElement => <StateCell row={row} />,
    header: "状態",
    key: "state",
  },
  {
    align: "end",
    cell: (row: OrganizationRow): ReactElement => <OrganizationActions props={props} row={row} />,
    header: "操作",
    key: "actions",
  },
];

const organizationKey = (row: Organization): string => row.id;
const rowKey = (row: OrganizationRow): string => row.organization.id;

const Panel = ({
  panel,
  at,
}: {
  readonly panel: LenderPanel;
  readonly at: "applications" | "organizations";
}): ReactElement | undefined => {
  if (panel.kind === "approve" && at === "applications") {
    return <TermsPanelPresentational panel={panel} />;
  }
  if (panel.kind === "lend" && at === "organizations") {
    return <TermsPanelPresentational panel={panel} />;
  }
  if (panel.kind === "settings" && at === "organizations") {
    return <SettingsPanelPresentational panel={panel} />;
  }
  if (panel.kind === "convert" && at === "organizations") {
    return <ConversionPanelPresentational panel={panel} />;
  }
  return undefined;
};

const Applications = ({ props }: { readonly props: LenderOrganizationsProps }): ReactElement => {
  const list = listProps(props.applications);
  return (
    <Section
      description="承認するまで、組織の VM の作成とメンバーの招待はできません。"
      title="組織の申請"
    >
      <ListState
        empty={applicationsEmpty}
        error={list.error}
        loadingLabel="申請を読み込み中"
        status={list.status}
      >
        <DataTable
          caption="組織の申請"
          columns={applicationColumns(props)}
          rowKey={organizationKey}
          rows={itemsOf(props.applications)}
        />
      </ListState>
    </Section>
  );
};

const Organizations = ({ props }: { readonly props: LenderOrganizationsProps }): ReactElement => {
  const list = listProps(props.organizations);
  return (
    <Section title="組織">
      <ListState
        empty={organizationsEmpty}
        error={list.error}
        loadingLabel="組織を読み込み中"
        status={list.status}
      >
        <DataTable
          caption="組織"
          columns={organizationColumns(props)}
          rowKey={rowKey}
          rows={itemsOf(props.organizations)}
        />
      </ListState>
    </Section>
  );
};

const LenderOrganizationsPresentational = (props: LenderOrganizationsProps): ReactElement => (
  <ConsolePagePresentational title={pageTitle}>
    <Stack gap="large">
      <Outcome outcome={props.outcome} />
      <Applications props={props} />
      <Panel at="applications" panel={props.panel} />
      <Organizations props={props} />
      <Panel at="organizations" panel={props.panel} />
      <InstallationsPresentational state={props.installations} />
    </Stack>
  </ConsolePagePresentational>
);

export { LenderOrganizationsPresentational };
