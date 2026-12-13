import type { ReactElement, ReactNode } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { UsageBar } from "../../../components/ui/UsageBar/UsageBar.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { hostStatusPresentation } from "../hostStatus.ts";
import { CapacityForm, TemplateForm } from "./hostForms.tsx";
import { hostMemoryGiB } from "./hostMemory.ts";
import type { DisableConfirmation, HostRow, Listing, TemplateRow, Update } from "./hostTypes.ts";

interface Props {
  readonly hosts: Listing<HostRow>;
  readonly templates: Listing<TemplateRow>;
  readonly busy: boolean;
  readonly failure?: string | undefined;
  readonly saved?: boolean | undefined;
  readonly now: Date;
  readonly registrationVersion?: number | undefined;
  readonly disableConfirmation?: DisableConfirmation | undefined;
  readonly onUpdate: (update: Update) => void;
}

const maintenanceLabel: Readonly<Record<string, string>> = {
  false: "保守中にする",
  true: "保守を解除",
};
const templateLabel: Readonly<Record<string, string>> = { false: "有効にする", true: "無効にする" };
const templateStatus: Readonly<Record<string, string>> = { false: "無効", true: "有効" };

const emptyHosts = {
  body: "提供ホストの情報が取得されると、ここに表示されます。",
  title: "提供ホストはありません",
};
const emptyTemplates = {
  body: "登録したテンプレートはここに表示されます。",
  title: "テンプレートはありません",
};
const noRetry = (): void => {
  /* 読み込み失敗時以外は使わない。 */
};

interface ListPanelProps<T> {
  readonly listing: Listing<T>;
  readonly empty: typeof emptyHosts;
  readonly loading: string;
  readonly children: ReactNode;
}

const ListPanel = <T,>({ listing, empty, loading, children }: ListPanelProps<T>): ReactElement => {
  if (listing.status === "error") {
    return (
      <ListState empty={empty} error={listing} loadingLabel={loading} status="error">
        {undefined}
      </ListState>
    );
  }
  return (
    <ListState
      empty={empty}
      error={{ message: "", onRetry: noRetry }}
      loadingLabel={loading}
      status={listing.status}
    >
      {children}
    </ListState>
  );
};

interface RowProps<T> {
  readonly row: T;
  readonly busy: boolean;
  readonly onUpdate: (update: Update) => void;
}

const lastObserved = "最終取得日時: ";
const unknownTime = "不明";

const HostObserved = ({
  host,
  now,
}: {
  readonly host: HostRow;
  readonly now: Date;
}): ReactElement | undefined => {
  if (host.observedAt === null) {
    return (
      <Text variant="muted">
        {lastObserved}
        {unknownTime}
      </Text>
    );
  }
  if (host.status === "unreachable") {
    return (
      <Text variant="muted">
        {lastObserved}
        <DateTime now={now} value={new Date(host.observedAt)} />
      </Text>
    );
  }
  return undefined;
};

const HostCard = ({
  row: host,
  busy,
  onUpdate,
  now,
}: RowProps<HostRow> & { readonly now: Date }): ReactElement => {
  const isMaintenance = host.status === "maintenance";
  const toggle = (): void => onUpdate({ id: host.id, kind: "maintenance", value: !isMaintenance });
  const label = maintenanceLabel[String(isMaintenance)];
  const capacityKey = [
    host.capacity.cpuCores,
    host.capacity.memoryMiB,
    host.capacity.storageGiB,
  ].join(":");
  return (
    <Card>
      <Stack>
        <Text variant="strong">{host.name}</Text>
        <StatusPill {...hostStatusPresentation[host.status]} />
        <HostObserved host={host} now={now} />
        <UsageBar
          label="CPU"
          used={host.allocated.cpuCores}
          limit={host.capacity.cpuCores}
          unit="コア"
        />
        <UsageBar
          label="メモリ"
          used={hostMemoryGiB(host.allocated.memoryMiB)}
          limit={hostMemoryGiB(host.capacity.memoryMiB)}
          unit="GiB"
        />
        <UsageBar
          label="ストレージ"
          used={host.allocated.storageGiB}
          limit={host.capacity.storageGiB}
          unit="GiB"
        />
        <CapacityForm busy={busy} host={host} key={capacityKey} onUpdate={onUpdate} />
        <Button
          aria-label={`${host.name}：${label}`}
          busy={busy}
          onClick={toggle}
          variant="secondary"
        >
          {label}
        </Button>
      </Stack>
    </Card>
  );
};

const disableFacts = [
  {
    detail: "このテンプレートを新しい VM の作成に使えなくなります。",
    lost: true,
    term: "使えなくなるもの",
  },
  { detail: "このテンプレートから作成済みの VM には影響しません。", term: "残るもの" },
] as const;

const TemplateDisablePanel = ({
  busy,
  row,
  confirmation,
}: {
  readonly busy: boolean;
  readonly row: TemplateRow;
  readonly confirmation?: DisableConfirmation | undefined;
}): ReactElement | undefined => {
  if (confirmation?.id !== row.id) {
    return undefined;
  }
  return (
    <ConfirmPanel
      busy={busy}
      confirmLabel="無効にする"
      facts={disableFacts}
      onCancel={confirmation.onCancel}
      onConfirm={confirmation.onConfirm}
      title={`「${row.name}」を無効にしますか`}
    />
  );
};

const TemplateCard = ({
  row,
  busy,
  onUpdate,
  confirmation,
}: RowProps<TemplateRow> & {
  readonly confirmation?: DisableConfirmation | undefined;
}): ReactElement => {
  const toggle = (): void => onUpdate({ id: row.id, kind: "enablement", value: !row.enabled });
  const label = templateLabel[String(row.enabled)];
  const status = templateStatus[String(row.enabled)];
  return (
    <Card>
      <Stack>
        <Text variant="strong">{row.name}</Text>
        <Text variant="muted">{status}</Text>
        <Button
          aria-label={`${row.name}：${label}`}
          busy={busy}
          onClick={toggle}
          variant="secondary"
        >
          {label}
        </Button>
        <TemplateDisablePanel busy={busy} confirmation={confirmation} row={row} />
      </Stack>
    </Card>
  );
};

const fixedSizes = "VM のサイズはあらかじめ決まっており、この画面では変更できません。";

export const HostsPresentational = ({
  hosts,
  templates,
  busy,
  failure,
  saved,
  now,
  registrationVersion,
  disableConfirmation,
  onUpdate,
}: Props): ReactElement => (
  <ConsolePagePresentational title="提供ホスト">
    {failure !== undefined && <Notice title={failure} tone="error" />}
    {saved === true && <Notice title="変更を保存しました。" tone="success" />}
    <Section title="貸出容量と使用量">
      <ListPanel empty={emptyHosts} listing={hosts} loading="提供ホストを読み込み中">
        {hosts.status === "ready" &&
          hosts.items.map((row) => (
            <HostCard busy={busy} key={row.id} now={now} onUpdate={onUpdate} row={row} />
          ))}
      </ListPanel>
    </Section>
    <Section title="テンプレート">
      <ListPanel empty={emptyTemplates} listing={templates} loading="テンプレートを読み込み中">
        {templates.status === "ready" &&
          templates.items.map((row) => (
            <TemplateCard
              busy={busy}
              confirmation={disableConfirmation}
              key={row.id}
              onUpdate={onUpdate}
              row={row}
            />
          ))}
      </ListPanel>
      {hosts.status === "ready" && (
        <TemplateForm
          busy={busy}
          hosts={hosts.items}
          key={registrationVersion}
          onUpdate={onUpdate}
        />
      )}
      <Text variant="muted">{fixedSizes}</Text>
    </Section>
  </ConsolePagePresentational>
);
