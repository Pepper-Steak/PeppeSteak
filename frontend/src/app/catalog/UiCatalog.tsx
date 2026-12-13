import { type ReactElement, useState } from "react";
import { AppShell } from "../../components/ui/AppShell/AppShell.tsx";
import { Avatar } from "../../components/ui/Avatar/Avatar.tsx";
import { Button, ButtonLink } from "../../components/ui/Button/Button.tsx";
import { Card, CardRow, Section } from "../../components/ui/Card/Card.tsx";
import { ChoiceGroup } from "../../components/ui/ChoiceGroup/ChoiceGroup.tsx";
import { CodeBlock } from "../../components/ui/CodeBlock/CodeBlock.tsx";
import { ConfirmPanel } from "../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { DataTable } from "../../components/ui/DataTable/DataTable.tsx";
import { DateTime } from "../../components/ui/DateTime/DateTime.tsx";
import { Field } from "../../components/ui/Field/Field.tsx";
import { Select } from "../../components/ui/Field/Select.tsx";
import { Textarea } from "../../components/ui/Field/Textarea.tsx";
import { TextInput } from "../../components/ui/Field/TextInput.tsx";
import { InfoTip, Term } from "../../components/ui/InfoTip/InfoTip.tsx";
import { ListState, type ListStatus } from "../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../components/ui/PageHeader/PageHeader.tsx";
import { Columns, Row, Stack } from "../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../components/ui/StatusPill/StatusPill.tsx";
import { Stepper } from "../../components/ui/Stepper/Stepper.tsx";
import { Switch } from "../../components/ui/Switch/Switch.tsx";
import { Text } from "../../components/ui/Text/Text.tsx";
import { UsageBar } from "../../components/ui/UsageBar/UsageBar.tsx";
import { CatalogNav } from "./CatalogNav.tsx";
import { Swatches } from "./Swatches.tsx";
import "./UiCatalog.css";

// 見本の値。画面の文言や仮のデータとして写さない。
const compactUsageLabel = "CPU（コンパクト）";

const sample = {
  all: "すべて",
  running: "動いている",
  publicName: "公開名",
  sshKey: "接続の鍵",
  noCapacity: "サーバーの空きが足りません。時間をおいてもう一度お試しください。",
  seeAll: "すべて見る",
  ready: "ふつうの中身",
  body: "ふだんの文章は 17px。説明や補足は小さい文字にする。",
  cancelDone: "停止をやめました",
  code: "ssh web-01",
  createVm: "VM を作成",
  deleteVm: "削除する",
  endLending: "貸出を終了する",
  figure: "3 台",
  later: "あとで",
  muted: "補足の文字は ink-muted。",
  noVm: "まだ VM はありません",
  reload: "読み込みに失敗しました",
  stopped: "web-01 を停止しました",
  strong: "強めの文字",
  user: "miyu@example.com",
} as const;

const minute = 60_000;
const hour: number = 60 * minute;
const day: number = 24 * hour;
const threeMinutes = 180_000;
const thirtyDays = 2_592_000_000;
const ago = (milliseconds: number): Date => new Date(now.getTime() - milliseconds);
const later = (milliseconds: number): Date => new Date(now.getTime() + milliseconds);
const now = new Date("2026-11-23T09:00:00+09:00");

interface SampleVm {
  readonly name: string;
  readonly plan: string;
  readonly cpu: number;
  readonly createdAt: Date;
}

const vms: readonly SampleVm[] = [
  { cpu: 2, createdAt: ago(threeMinutes), name: "web-01", plan: "小さめ" },
  { cpu: 4, createdAt: ago(2 * day), name: "db-01", plan: "ふつう" },
  { cpu: 8, createdAt: ago(thirtyDays), name: "build-01", plan: "大きめ" },
];

const noop = (): void => undefined;

const Buttons = (): ReactElement => {
  const [busy, setBusy] = useState<boolean>(false);
  const [chip, setChip] = useState("all");
  const toggleBusy = (): void => setBusy(!busy);
  const pickAll = (): void => setChip("all");
  const pickRunning = (): void => setChip("running");
  return (
    <Section description="primary は1画面に1つ。danger は確認パネルの中だけ。" title="Button">
      <Card>
        <Row>
          <Button busy={busy} onClick={toggleBusy} variant="primary">
            {sample.createVm}
          </Button>
          <Button onClick={noop}>{sample.later}</Button>
          <Button onClick={noop} variant="text">
            {sample.code}
          </Button>
          <Button onClick={noop} variant="danger-text">
            {sample.deleteVm}
          </Button>
          <Button onClick={noop} variant="danger">
            {sample.deleteVm}
          </Button>
          <Button disabled={true} variant="danger">
            {sample.deleteVm}
          </Button>
          <ButtonLink to="/_ui">{sample.later}</ButtonLink>
        </Row>
        <Row>
          <Button onClick={pickAll} pressed={chip === "all"} size="compact">
            {sample.all}
          </Button>
          <Button onClick={pickRunning} pressed={chip === "running"} size="compact">
            {sample.running}
          </Button>
        </Row>
      </Card>
    </Section>
  );
};

const Status = (): ReactElement => (
  <Section title="StatusPill・Stepper・UsageBar・DateTime">
    <Card>
      <Row>
        <StatusPill label="動いています" tone="ok" />
        <StatusPill label="作成中" tone="running" />
        <StatusPill label="期限が近い" tone="warn" />
        <StatusPill label="失敗" tone="error" />
        <StatusPill label="止まっています" tone="off" />
      </Row>
      <Row>
        <StatusPill label="正常" tone="ok" variant="plain" />
        <StatusPill label="終了処理中" tone="running" variant="plain" />
        <StatusPill label="注意" tone="warn" variant="plain" />
        <StatusPill label="異常" tone="error" variant="plain" />
      </Row>
      <Stepper
        label="登録の進み具合"
        steps={[
          { label: "受け付け", state: "done" },
          { label: "証明書の発行", state: "now" },
          { label: "公開", state: "later" },
        ]}
      />
      <Columns width="compact">
        <UsageBar label="CPU" limit={8} unit="コア" used={6} />
        <UsageBar label="メモリ" limit={16} unit="GB" used={16} />
        <UsageBar label="ディスク" limit={400} unit="GiB" used={120} />
        <div>
          <span>{compactUsageLabel}</span>
          <UsageBar compact={true} label="CPU" limit={8} unit="コア" used={6} />
        </div>
      </Columns>
      <Row>
        <DateTime now={now} value={ago(threeMinutes)} />
        <DateTime kind="deadline" now={now} value={later(2 * day)} />
        <DateTime now={now} value={ago(thirtyDays)} />
      </Row>
    </Card>
  </Section>
);

const TypeSamples = (): ReactElement => (
  <Section techName="Text・Heading" title="文字">
    <Card>
      <Text>{sample.body}</Text>
      <Text variant="muted">{sample.muted}</Text>
      <Text variant="strong">{sample.strong}</Text>
      <Text variant="figure">{sample.figure}</Text>
      <Text variant="code">{sample.code}</Text>
      <CodeBlock value={`Host ${sample.code}\n  User ubuntu`} />
      <Row>
        <Text>{sample.publicName}</Text>
        <InfoTip label="公開名とは" tip="Web で公開するときの名前。URL の先頭になります。" />
        <Term tip="VM に入るための鍵。公開鍵だけを登録します。">{sample.sshKey}</Term>
      </Row>
    </Card>
  </Section>
);

const Fields = (): ReactElement => {
  const [name, setName] = useState("web-01");
  const [key, setKey] = useState("");
  const [plan, setPlan] = useState("small");
  return (
    <Section techName="Field・TextInput・Textarea・Select" title="入力">
      <Card>
        <Field
          hint="半角の英数字とハイフン。あとから変えられません。"
          label="VM の名前"
          ok="使えます"
        >
          <TextInput mono={true} onChange={setName} placeholder="例: web-01" value={name} />
        </Field>
        <Field
          error="秘密鍵が貼り付けられています。.pub で終わるファイルの中身を貼ってください。"
          label="公開鍵"
        >
          <Textarea mono={true} onChange={setKey} value={key} />
        </Field>
        <Field label="大きさ">
          <Select
            onChange={setPlan}
            options={[
              { label: "小さめ", value: "small" },
              { label: "ふつう", value: "medium" },
            ]}
            value={plan}
          />
        </Field>
      </Card>
    </Section>
  );
};

const Choices = (): ReactElement => {
  const [purpose, setPurpose] = useState("web");
  const [enabled, setEnabled] = useState<boolean>(true);
  return (
    <Section techName="ChoiceGroup・Switch" title="選ぶ">
      <ChoiceGroup
        choices={[
          {
            badge: "おすすめ",
            body: "Web サイトや API を動かす。",
            title: "Web サービス",
            value: "web",
          },
          { body: "ビルドやテストを走らせる。", title: "作業用", value: "work" },
          { body: "データを置いておく。", title: "データベース", value: "db" },
        ]}
        legend="何に使いますか"
        onChange={setPurpose}
        value={purpose}
      />
      <Card>
        <Switch checked={enabled} label="鍵の照会" onChange={setEnabled} />
      </Card>
    </Section>
  );
};

const Notices = (): ReactElement => {
  const [hasUndone, setUndone] = useState<boolean>(false);
  const undo = (): void => setUndone(true);
  let stoppedNotice = <Notice title={sample.stopped} tone="success" undo={{ onUndo: undo }} />;
  if (hasUndone) {
    stoppedNotice = <Notice title={sample.cancelDone} tone="success" />;
  }
  return (
    <Section title="Notice">
      <Stack>
        {stoppedNotice}
        <Notice title="作成できませんでした" tone="error">
          {sample.noCapacity}
        </Notice>
        <Notice title="貸出の期限まであと 3 日です" tone="warn" />
        <Notice title="公開まで最大 5 分かかります" tone="note" />
      </Stack>
    </Section>
  );
};

const Cards = (): ReactElement => (
  <Section
    actions={
      <Button onClick={noop} variant="text">
        {sample.seeAll}
      </Button>
    }
    techName="Section・Card・CardRow"
    title="カード"
  >
    <Card variant="list">
      {vms.map((vm) => (
        <CardRow key={vm.name} selected={vm.name === "web-01"}>
          <Text variant="strong">{vm.name}</Text>
          <StatusPill label="動いています" tone="ok" />
          <Text variant="muted">{vm.plan}</Text>
        </CardRow>
      ))}
    </Card>
  </Section>
);

const vmKey = (vm: SampleVm): string => vm.name;

const Table = (): ReactElement => (
  <Section description="720px 以下では1行ずつのカードになる。" techName="DataTable" title="表">
    <DataTable
      caption="VM の一覧"
      columns={[
        { cell: (vm: SampleVm): string => vm.name, header: "名前", key: "name" },
        { cell: (vm: SampleVm): string => vm.plan, header: "大きさ", key: "plan" },
        { align: "end", cell: (vm: SampleVm): number => vm.cpu, header: "CPU", key: "cpu" },
        {
          cell: (vm: SampleVm): ReactElement => <DateTime now={now} value={vm.createdAt} />,
          header: "作成",
          key: "created",
        },
      ]}
      rowKey={vmKey}
      rows={vms}
    />
  </Section>
);

const listStatuses: readonly ListStatus[] = ["loading", "empty", "error", "ready"];

const StatusChip = ({
  status,
  current,
  onPick,
}: {
  readonly status: ListStatus;
  readonly current: ListStatus;
  readonly onPick: (status: ListStatus) => void;
}): ReactElement => {
  const pick = (): void => onPick(status);
  return (
    <Button onClick={pick} pressed={status === current} size="compact">
      {status}
    </Button>
  );
};

const Lists = (): ReactElement => {
  const [status, setStatus] = useState<ListStatus>("empty");
  return (
    <Section techName="ListState" title="一覧の状態">
      <Row>
        {listStatuses.map((entry) => (
          <StatusChip current={status} key={entry} onPick={setStatus} status={entry} />
        ))}
      </Row>
      <ListState
        empty={{
          action: <ButtonLink to="/_ui">{sample.createVm}</ButtonLink>,
          body: "VM を作ると、ここに並びます。",
          title: sample.noVm,
        }}
        error={{ message: sample.reload, onRetry: noop }}
        loadingLabel="VM の一覧を読み込んでいます"
        status={status}
      >
        <Card>
          <Text>{sample.ready}</Text>
        </Card>
      </ListState>
    </Section>
  );
};

type OpenConfirm = "none" | "delete" | "end";

const Confirms = (): ReactElement => {
  const [open, setOpen] = useState<OpenConfirm>("none");
  const close = (): void => setOpen("none");
  const openDelete = (): void => setOpen("delete");
  const openEnd = (): void => setOpen("end");
  return (
    <Section
      description="段階 2 は確認だけ。段階 3 は名前の入力で確定。開くとパネルへフォーカスが移り、Esc でやめる。"
      techName="ConfirmPanel"
      title="確認"
    >
      <Row>
        <Button onClick={openDelete} variant="danger-text">
          {sample.deleteVm}
        </Button>
        <Button onClick={openEnd} variant="danger-text">
          {sample.endLending}
        </Button>
      </Row>
      {open === "delete" && (
        <ConfirmPanel
          confirmLabel="削除する"
          facts={[
            { detail: "VM とディスクの中身", lost: true, term: "消えるもの" },
            { detail: "接続の鍵、操作履歴", term: "残るもの" },
          ]}
          onCancel={close}
          onConfirm={close}
          title="「web-01」を削除しますか"
        />
      )}
      {open === "end" && (
        <ConfirmPanel
          confirmLabel="貸出を終了する"
          facts={[{ detail: "借り手の VM 3 台", lost: true, term: "消えるもの" }]}
          onCancel={close}
          onConfirm={close}
          requireName="team-a"
          title="「team-a」への貸出を終了しますか"
        />
      )}
    </Section>
  );
};

/** 共通部品の一覧（開発サーバーの /console/_ui）。部品を足したら、ここにすべての状態を並べる。 */
export const UiCatalog = (): ReactElement => (
  <AppShell nav={<CatalogNav user={sample.user} />}>
    <div className="ps-catalog">
      <PageHeader
        actions={
          <Button onClick={noop} variant="primary">
            {sample.createVm}
          </Button>
        }
        back={{ label: "ホーム", to: "/" }}
        owner="自分"
        title="部品の一覧"
      />
      <Section description="画面では役割の名前だけを使う。" techName="tokens" title="色の役割">
        <Swatches />
      </Section>
      <TypeSamples />
      <Buttons />
      <Section title="Avatar">
        <Avatar
          description="Octocat のアバター"
          src="https://avatars.githubusercontent.com/u/583231"
        />
      </Section>
      <Status />
      <Notices />
      <Fields />
      <Choices />
      <Cards />
      <Table />
      <Lists />
      <Confirms />
    </div>
  </AppShell>
);
