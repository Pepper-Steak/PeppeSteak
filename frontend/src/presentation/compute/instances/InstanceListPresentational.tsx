import type { ReactElement, ReactNode } from "react";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import {
  instanceLifecycleLabel,
  instanceLifecycleTone,
  instancePowerLabel,
  instancePowerTone,
} from "../../instanceLabels.ts";
import { ButtonLink } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { type DataColumn, DataTable } from "../../ui/DataTable/DataTable.tsx";
import { DateTime } from "../../ui/DateTime/DateTime.tsx";
import { ListState } from "../../ui/ListState/ListState.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { StatusPill } from "../../ui/StatusPill/StatusPill.tsx";
import { UsageBar } from "../../ui/UsageBar/UsageBar.tsx";
import type {
  InstanceListItem,
  InstanceListLending,
  InstanceListProps,
} from "./instanceListTypes.ts";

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

interface ReadyProps {
  readonly instances: readonly InstanceListItem[];
  readonly lending: InstanceListLending;
  readonly now: Date;
  readonly onRetry: () => void;
}

type Props = InstanceListProps;

const instanceLink = (instance: InstanceListItem): ReactElement => (
  <ButtonLink to={`/borrower/vms/${encodeURIComponent(instance.id)}`} variant="text">
    {instance.name}
  </ButtonLink>
);

const observedAt = (instance: InstanceListItem, now: Date): ReactNode => {
  if (instance.observedAt === null) {
    return copy.unknown;
  }
  return <DateTime now={now} value={new globalThis.Date(instance.observedAt)} />;
};

const instanceColumns = (now: Date): readonly DataColumn<InstanceListItem>[] => [
  {
    cell: (instance: InstanceListItem): ReactNode => instanceLink(instance),
    header: "VM",
    key: "name",
  },
  {
    cell: (instance: InstanceListItem): ReactElement => (
      <StatusPill
        label={instanceLifecycleLabel(instance.lifecycle)}
        tone={instanceLifecycleTone(instance.lifecycle)}
      />
    ),
    header: "作成から削除まで",
    key: "lifecycle",
  },
  {
    cell: (instance: InstanceListItem): ReactElement => (
      <StatusPill
        label={instancePowerLabel(instance.observedState)}
        tone={instancePowerTone(instance.observedState)}
      />
    ),
    header: "電源",
    key: "power",
  },
  {
    cell: (instance: InstanceListItem): ReactNode => observedAt(instance, now),
    header: "最終取得",
    key: "observedAt",
  },
];

const instanceRowKey = (instance: InstanceListItem): string => instance.id;
const noAction = (): void => undefined;

const Usage = ({
  lending,
}: {
  readonly lending: InstanceListLending;
}): ReactElement | undefined => {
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

const PausedNotice = ({
  lending,
}: {
  readonly lending: InstanceListLending;
}): ReactElement | undefined => {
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
  errors,
  message,
  onRetry,
}: {
  readonly errors: readonly (Error | null | undefined)[];
  readonly message: string;
  readonly onRetry: () => void;
}): ReactElement => <ApiReadFeedback errors={errors} onRetry={onRetry} title={message} />;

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
    return <ErrorNotice errors={props.errors} message={props.message} onRetry={props.onRetry} />;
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
