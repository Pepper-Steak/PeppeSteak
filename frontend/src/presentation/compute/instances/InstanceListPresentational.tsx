import type { ReactElement, ReactNode } from "react";
import type {
  ConsoleLending,
  NoConsoleLending,
} from "../../../application/lending/consoleReads.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Button, ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { type DataColumn, DataTable } from "../../ui/DataTable/DataTable.tsx";
import { DateTime } from "../../ui/DateTime/DateTime.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { UsageBar } from "../../ui/UsageBar/UsageBar.tsx";

const copy = {
  create: "VM を作成",
  emptyBody: "テンプレートとサイズを選んで VM を作成できます。",
  emptyTitle: "VM はまだありません。",
  emptyOwner: "表示できる持ち主がありません。",
  loading: "VM を読み込んでいます",
  loadingError: "VM を取得できませんでした。",
  loadingTitle: "VM を読み込んでいます。",
  paused: "貸出は一時停止中です。VM を作成できません。",
  retry: "再試行",
  title: "VM の一覧",
  unknown: "不明",
  usageTitle: "VM の上限",
} as const;

type Lending = ConsoleLending | NoConsoleLending;

interface ReadyProps {
  readonly instances: readonly ComputeInstance[];
  readonly lending: Lending;
  readonly now: Date;
  readonly onRetry: () => void;
}

type Props =
  | { readonly state: "no-owner"; readonly ownerLabel: string | undefined }
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly message: string;
      readonly onRetry: () => void;
    }
  | (ReadyProps & { readonly state: "ready"; readonly ownerLabel: string | undefined });

const lifecycleLabel = (
  instance: ComputeInstance,
): "作成中" | "削除中" | "初回起動待ち" | "利用可能" => {
  if (instance.lifecycle === "creating") {
    return "作成中";
  }
  if (instance.lifecycle === "deleting") {
    return "削除中";
  }
  if (instance.lifecycle === "awaiting_first_boot") {
    return "初回起動待ち";
  }
  return "利用可能";
};

const lifecycleTone = (instance: ComputeInstance): "ok" | "running" => {
  if (instance.lifecycle === "ready") {
    return "ok";
  }
  return "running";
};

const powerLabel = (state: ComputeInstance["observedState"]): "稼働中" | "停止中" | "不明" => {
  if (state === "running") {
    return "稼働中";
  }
  if (state === "stopped") {
    return "停止中";
  }
  return copy.unknown;
};

const powerTone = (state: ComputeInstance["observedState"]): "ok" | "off" | "warn" => {
  if (state === "running") {
    return "ok";
  }
  if (state === "stopped") {
    return "off";
  }
  return "warn";
};

const instanceLink = (instance: ComputeInstance): ReactElement => (
  <ButtonLink to={`/borrower/vms/${encodeURIComponent(instance.id)}`} variant="text">
    {instance.name}
  </ButtonLink>
);

const observedAt = (instance: ComputeInstance, now: Date): ReactNode => {
  if (instance.observedAt === null) {
    return copy.unknown;
  }
  return <DateTime now={now} value={new globalThis.Date(instance.observedAt)} />;
};

const instanceColumns = (now: Date): readonly DataColumn<ComputeInstance>[] => [
  {
    cell: (instance: ComputeInstance): ReactNode => instanceLink(instance),
    header: "VM",
    key: "name",
  },
  {
    cell: (instance: ComputeInstance): ReactElement => (
      <StatusPill label={lifecycleLabel(instance)} tone={lifecycleTone(instance)} />
    ),
    header: "作成から削除まで",
    key: "lifecycle",
  },
  {
    cell: (instance: ComputeInstance): ReactElement => (
      <StatusPill
        label={powerLabel(instance.observedState)}
        tone={powerTone(instance.observedState)}
      />
    ),
    header: "電源",
    key: "power",
  },
  {
    cell: (instance: ComputeInstance): ReactNode => observedAt(instance, now),
    header: "最終取得",
    key: "observedAt",
  },
];

const instanceRowKey = (instance: ComputeInstance): string => instance.id;
const noAction = (): void => undefined;

const Usage = ({ lending }: { readonly lending: Lending }): ReactElement | undefined => {
  if (lending.kind === "none") {
    return undefined;
  }
  return (
    <Section title={copy.usageTitle}>
      <Card>
        <UsageBar
          label="VM"
          limit={lending.limits.instanceCount}
          unit="台"
          used={lending.usage.instanceCount}
        />
      </Card>
    </Section>
  );
};

const PausedNotice = ({ lending }: { readonly lending: Lending }): ReactElement | undefined => {
  if (lending.kind === "none" || lending.status !== "paused") {
    return undefined;
  }
  return <Notice title={copy.paused} tone="warn" />;
};

const ReadyList = ({ instances, lending, now, onRetry }: ReadyProps): ReactElement => {
  let listStatus: "empty" | "ready" = "ready";
  if (instances.length === 0) {
    listStatus = "empty";
  }
  return (
    <>
      <Usage lending={lending} />
      <PausedNotice lending={lending} />
      <ListState
        empty={{
          action: (
            <ButtonLink to="/borrower/vms/create" variant="primary">
              {copy.create}
            </ButtonLink>
          ),
          body: copy.emptyBody,
          title: copy.emptyTitle,
        }}
        error={{ message: copy.loadingError, onRetry }}
        loadingLabel={copy.loading}
        status={listStatus}
      >
        <DataTable
          caption={copy.title}
          columns={instanceColumns(now)}
          rowKey={instanceRowKey}
          rows={instances}
        />
      </ListState>
    </>
  );
};

const ErrorNotice = ({
  message,
  onRetry,
}: {
  readonly message: string;
  readonly onRetry: () => void;
}): ReactElement => (
  <Notice
    actions={
      <Button onClick={onRetry} variant="on-tint">
        {copy.retry}
      </Button>
    }
    title={message}
    tone="error"
  />
);

const ScreenBody = (props: Props): ReactElement => {
  if (props.state === "no-owner") {
    return <Notice title={copy.emptyOwner} tone="note" />;
  }
  if (props.state === "loading") {
    return (
      <ListState
        empty={{ body: copy.emptyBody, title: copy.emptyTitle }}
        error={{ message: copy.loadingError, onRetry: noAction }}
        loadingLabel={copy.loading}
        status="loading"
      >
        <Card>
          <div aria-hidden="true" />
        </Card>
      </ListState>
    );
  }
  if (props.state === "error") {
    return <ErrorNotice message={props.message} onRetry={props.onRetry} />;
  }
  return <ReadyList {...props} />;
};

export const InstanceListPresentational = (props: Props): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title="VM" techName="仮想マシン">
    <Section
      actions={
        <ButtonLink to="/borrower/vms/create" variant="primary">
          {copy.create}
        </ButtonLink>
      }
      title="VM を管理"
    >
      <ScreenBody {...props} />
    </Section>
  </ConsolePagePresentational>
);
