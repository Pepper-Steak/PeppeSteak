import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { type DataColumn, DataTable } from "../../../components/ui/DataTable/DataTable.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { Select } from "../../../components/ui/Field/Select.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type {
  ConversionPanel,
  GitHubConversionPreview,
  GitHubInstallation,
  InstallationsState,
} from "./lenderOrganizationTypes.ts";
import { itemsOf, listProps } from "./listHelpers.ts";

const installationsEmpty = {
  body: "Org の owner が PeppeSteak の GitHub App をインストールすると、ここに候補が出ます。",
  title: "インストール済みの Org はありません",
};
const createLabel = "組織を作る";
const linkedLabel = "連携済み";
const closeLabel = "閉じる";
const noneLabel = "なし";
const noChoicesBody =
  "連携していないインストール先がありません。先に Org に GitHub App を入れてもらってください。";
const InstallationAction = ({
  installation,
  state,
}: {
  readonly installation: GitHubInstallation;
  readonly state: InstallationsState;
}): ReactElement => {
  const create = (): void => state.onCreate(installation.githubOrg.id);
  if (installation.organizationId !== undefined) {
    return <Text variant="muted">{linkedLabel}</Text>;
  }
  return (
    <Button
      busy={state.creatingOrgId === installation.githubOrg.id}
      onClick={create}
      size="compact"
      variant="text"
    >
      {createLabel}
    </Button>
  );
};

const installationColumns = (
  state: InstallationsState,
): readonly DataColumn<GitHubInstallation>[] => [
  { cell: (row: GitHubInstallation): string => row.githubOrg.name, header: "Org", key: "name" },
  { cell: (row: GitHubInstallation): string => row.githubOrg.id, header: "ID", key: "id" },
  {
    align: "end",
    cell: (row: GitHubInstallation): ReactElement => (
      <InstallationAction installation={row} state={state} />
    ),
    header: "操作",
    key: "action",
  },
];

const installationKey = (row: GitHubInstallation): string => row.githubOrg.id;

const InstallationsPresentational = ({
  state,
}: {
  readonly state: InstallationsState;
}): ReactElement => {
  const list = listProps(state.list);
  return (
    <Section
      description="インストールだけでは何も起きません。Org を選んで組織を作り、貸出を付けます。"
      title="GitHub の Org と連携する"
    >
      <Stack>
        <CreateError message={state.error} />
        <ListState
          empty={installationsEmpty}
          error={list.error}
          loadingLabel="インストール先を読み込み中"
          status={list.status}
        >
          <DataTable
            caption="インストール済みの Org"
            columns={installationColumns(state)}
            rowKey={installationKey}
            rows={itemsOf(state.list)}
          />
        </ListState>
      </Stack>
    </Section>
  );
};

const CreateError = ({
  message,
}: {
  readonly message: string | undefined;
}): ReactElement | undefined => {
  if (message === undefined) {
    return undefined;
  }
  return (
    <Notice title="組織を作れませんでした" tone="error">
      {message}
    </Notice>
  );
};

const previewFacts = (
  organizationName: string,
  preview: GitHubConversionPreview,
): readonly { readonly term: string; readonly detail: string; readonly lost?: boolean }[] => {
  const removed =
    preview.removedMembers.map(({ displayName }) => displayName).join("、") || noneLabel;
  return [
    { detail: removed, lost: true, term: "外れる人（Workspace 全体から入った人）" },
    { detail: `${preview.organizationAdminCount} 人の役割`, lost: true, term: "組織の管理者" },
    { detail: `${preview.unusedInvitationCount} 件`, lost: true, term: "使っていない招待" },
    {
      detail: `${organizationName} の貸出と、招待で入った人（貸し手だけが外せます）`,
      term: "残るもの",
    },
  ];
};

const ConversionChoices = ({ panel }: { readonly panel: ConversionPanel }): ReactElement => {
  if (panel.choices.length === 0) {
    return (
      <Notice title="選べる Org がありません" tone="note">
        {noChoicesBody}
      </Notice>
    );
  }
  const options = [
    { label: "連携する Org を選ぶ", value: "" },
    ...panel.choices.map(({ githubOrg }) => ({
      label: `${githubOrg.name}（ID ${githubOrg.id}）`,
      value: githubOrg.id,
    })),
  ];
  return (
    <Field label="連携する Org">
      <Select onChange={panel.onSelect} options={options} value={panel.selectedOrgId} />
    </Field>
  );
};

const ConversionPreview = ({
  panel,
}: {
  readonly panel: ConversionPanel;
}): ReactElement | undefined => {
  if (panel.preview.status !== "ready" || panel.selectedOrgId === "") {
    return undefined;
  }
  const [preview] = panel.preview.items;
  if (preview === undefined) {
    return undefined;
  }
  return (
    <ConfirmPanel
      busy={panel.converting}
      confirmLabel="切り替える"
      facts={previewFacts(panel.organization.name, preview)}
      key={`${preview.confirmation}:${panel.selectedOrgId}`}
      onCancel={panel.onClose}
      onConfirm={panel.onConfirm}
      requireName={panel.organization.name}
      title={`${panel.organization.name} を GitHub の Org 連携に切り替えます。元には戻せません`}
    />
  );
};

const ConversionPanelPresentational = ({
  panel,
}: {
  readonly panel: ConversionPanel;
}): ReactElement => {
  const list = listProps(panel.preview);
  return (
    <Section
      description="切り替える前に、外れる人を確認します。"
      title="招待制の組織から切り替える"
    >
      <Stack>
        <CreateError message={panel.error} />
        <Card>
          <Stack>
            <ConversionChoices panel={panel} />
            <Row>
              <Button onClick={panel.onClose} variant="text">
                {closeLabel}
              </Button>
            </Row>
          </Stack>
        </Card>
        <ListState
          empty={installationsEmpty}
          error={list.error}
          loadingLabel="外れる人を確認中"
          status={list.status}
        >
          <ConversionPreview panel={panel} />
        </ListState>
      </Stack>
    </Section>
  );
};

export { ConversionPanelPresentational, InstallationsPresentational };
