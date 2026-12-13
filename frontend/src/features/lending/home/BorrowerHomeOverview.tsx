import type { ReactElement } from "react";
import type { ConsoleLending, Lending } from "../../../api/lending.ts";
import { ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { UsageBar } from "../../../components/ui/UsageBar/UsageBar.tsx";
import type { ExpiryStage } from "../expiryStage.ts";
import type { DoneKind, NextAction } from "./borrowerHomeTypes.ts";

const copy = {
  extendHelp: "期限の延長については貸し手に相談してください。",
  history: "操作履歴を見る",
  next: "次にやること",
  noLending: "現在の貸出はありません。貸し手に相談してください。",
  usage: "使用量",
  vmCreate: "VM を作成",
} as const;

const expiryTitles: Readonly<Record<ExpiryStage, string>> = {
  expired: "貸出の期限が切れています",
  normal: "貸出の期限",
  soon: "貸出の期限が近づいています",
  urgent: "貸出の期限がまもなく到来します",
};

const lendingStatusLabel = (
  status: ConsoleLending["status"],
): "貸出中" | "一時停止中" | "終了処理中" | "終了済み" => {
  if (status === "active") {
    return "貸出中";
  }
  if (status === "paused") {
    return "一時停止中";
  }
  if (status === "terminating") {
    return "終了処理中";
  }
  return "終了済み";
};

const DoneNotice = ({ kind }: { readonly kind: DoneKind }): ReactElement | undefined => {
  if (kind === "none") {
    return undefined;
  }
  if (kind === "created") {
    return <Notice title="VM の作成を受け付けました。" tone="success" />;
  }
  if (kind === "published") {
    return <Notice title="Web 公開の操作が完了しました。" tone="success" />;
  }
  return <Notice title="操作が完了しませんでした。操作履歴を確認してください。" tone="error" />;
};

const Usage = ({ lending }: { readonly lending: ConsoleLending }): ReactElement => (
  <Section title={copy.usage}>
    <Card>
      <Stack>
        <UsageBar
          label="VM"
          limit={lending.limits.instanceCount}
          unit="台"
          used={lending.usage.instanceCount}
        />
        <UsageBar
          label="CPU"
          limit={lending.limits.cpuCores}
          unit="コア"
          used={lending.usage.cpuCores}
        />
        <UsageBar
          label="メモリ"
          limit={lending.limits.memoryMiB}
          unit="MiB"
          used={lending.usage.memoryMiB}
        />
        <UsageBar
          label="保存容量"
          limit={lending.limits.storageGiB}
          unit="GiB"
          used={lending.usage.storageGiB}
        />
        <UsageBar
          label="公開名"
          limit={lending.limits.publicNameCount}
          unit="個"
          used={lending.usage.publicNameCount}
        />
      </Stack>
    </Card>
  </Section>
);

const LendingNotices = ({
  lending,
  expiry,
}: {
  readonly lending: Lending;
  readonly expiry: ExpiryStage | undefined;
}): ReactElement => {
  let expiration: ReactElement | undefined;
  if (lending.kind === "present" && expiry !== undefined && expiry !== "normal") {
    expiration = (
      <Notice title={expiryTitles[expiry]} tone="warn">
        {copy.extendHelp}
      </Notice>
    );
  }
  let paused: ReactElement | undefined;
  if (lending.kind === "present" && lending.status === "paused") {
    paused = <Notice title="貸出は一時停止中です。VM の起動・停止はできません。" tone="warn" />;
  }
  let missing: ReactElement | undefined;
  if (lending.kind === "none") {
    missing = <Notice title={copy.noLending} tone="note" />;
  }
  return (
    <>
      {missing}
      {paused}
      {expiration}
    </>
  );
};

const LendingSummary = ({
  lending,
  now,
}: {
  readonly lending: Lending;
  readonly now: Date;
}): ReactElement | undefined => {
  if (lending.kind === "none") {
    return undefined;
  }
  return (
    <Section title="貸出の期限">
      <Card>
        <Row align="between">
          <Text>{`状態: ${lendingStatusLabel(lending.status)}`}</Text>
          <DateTime now={now} value={new globalThis.Date(lending.expiresAt)} />
        </Row>
      </Card>
    </Section>
  );
};

interface NextActionCopy {
  readonly title: string;
  readonly href: string;
  readonly label: string;
}

const nextActionCopy = (next: NextAction): NextActionCopy => {
  if (next === "start") {
    return {
      href: "/borrower/start",
      label: "はじめに",
      title: "接続の鍵を登録して、利用を始めましょう。",
    };
  }
  if (next === "publish") {
    return {
      href: "/borrower/publications",
      label: "Web で公開",
      title: "VM の準備ができたら、Web で公開できます。",
    };
  }
  if (next === "retry") {
    return {
      href: "/borrower/operations",
      label: copy.history,
      title: "失敗した操作を確認してください。",
    };
  }
  return {
    href: "/borrower/vms/create",
    label: copy.vmCreate,
    title: "VM を作成して始めましょう。",
  };
};

const NextActionSection = ({ next }: { readonly next: NextAction }): ReactElement => {
  const action = nextActionCopy(next);
  return (
    <Section title={copy.next}>
      <Card>
        <Text>{action.title}</Text>
        <ButtonLink to={action.href} variant="primary">
          {action.label}
        </ButtonLink>
      </Card>
    </Section>
  );
};

const BorrowerHomeOverview = ({
  done,
  expiry,
  lending,
  next,
  now,
}: {
  readonly done: DoneKind;
  readonly expiry: ExpiryStage | undefined;
  readonly lending: Lending;
  readonly next: NextAction;
  readonly now: Date;
}): ReactElement => {
  let usage: ReactElement | undefined;
  if (lending.kind === "present") {
    usage = <Usage lending={lending} />;
  }
  return (
    <>
      <DoneNotice kind={done} />
      <LendingNotices expiry={expiry} lending={lending} />
      <LendingSummary lending={lending} now={now} />
      {usage}
      <NextActionSection next={next} />
    </>
  );
};

export { BorrowerHomeOverview, DoneNotice };
