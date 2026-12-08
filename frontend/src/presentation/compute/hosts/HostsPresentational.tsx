import type { ReactElement, ReactNode } from "react";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Button } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { Stack } from "../../ui/Stack/Stack.tsx";
import { Text } from "../../ui/Text/Text.tsx";
import { UsageBar } from "../../ui/UsageBar/UsageBar.tsx";
import { CapacityForm, TemplateForm } from "./hostForms.tsx";
import type { HostRow, Listing, TemplateRow, Update } from "./hostTypes.ts";

interface Props {
  readonly hosts: Listing<HostRow>;
  readonly templates: Listing<TemplateRow>;
  readonly busy: boolean;
  readonly failure?: string | undefined;
  readonly saved?: boolean | undefined;
  readonly onUpdate: (update: Update) => void;
}

const maintenanceLabel: Readonly<Record<string, string>> = {
  false: "保守中にする",
  true: "保守を解除",
};
const templateLabel: Readonly<Record<string, string>> = { false: "有効にする", true: "無効にする" };
const templateStatus: Readonly<Record<string, string>> = { false: "無効", true: "有効" };

const hostStatus = {
  maintenance: "保守中",
  online: "稼働中",
  unreachable: "接続できません",
} as const;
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

const HostCard = ({ row: host, busy, onUpdate }: RowProps<HostRow>): ReactElement => {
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
        <Text variant="muted">{hostStatus[host.status]}</Text>
        <UsageBar
          label="CPU"
          used={host.allocated.cpuCores}
          limit={host.capacity.cpuCores}
          unit="コア"
        />
        <UsageBar
          label="メモリ"
          used={host.allocated.memoryMiB}
          limit={host.capacity.memoryMiB}
          unit="MiB"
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

const TemplateCard = ({ row, busy, onUpdate }: RowProps<TemplateRow>): ReactElement => {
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
  onUpdate,
}: Props): ReactElement => (
  <ConsolePagePresentational title="提供ホスト">
    {failure !== undefined && <Notice title={failure} tone="error" />}
    {saved === true && <Notice title="変更を保存しました。" tone="success" />}
    <Section title="貸出容量と使用量">
      <ListPanel empty={emptyHosts} listing={hosts} loading="提供ホストを読み込み中">
        {hosts.status === "ready" &&
          hosts.items.map((row) => (
            <HostCard busy={busy} key={row.id} onUpdate={onUpdate} row={row} />
          ))}
      </ListPanel>
    </Section>
    <Section title="テンプレート">
      <ListPanel empty={emptyTemplates} listing={templates} loading="テンプレートを読み込み中">
        {templates.status === "ready" &&
          templates.items.map((row) => (
            <TemplateCard busy={busy} key={row.id} onUpdate={onUpdate} row={row} />
          ))}
      </ListPanel>
      {hosts.status === "ready" && (
        <TemplateForm busy={busy} hosts={hosts.items} onUpdate={onUpdate} />
      )}
      <Text variant="muted">{fixedSizes}</Text>
    </Section>
  </ConsolePagePresentational>
);
