import type { FormEvent, ReactElement } from "react";
import { Button } from "../ui/Button/Button.tsx";
import { Card } from "../ui/Card/Card.tsx";
import { Field } from "../ui/Field/Field.tsx";
import { Select } from "../ui/Field/Select.tsx";
import { TextInput } from "../ui/Field/TextInput.tsx";
import { ListState } from "../ui/ListState/ListState.tsx";
import { Notice } from "../ui/Notice/Notice.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Row, Stack } from "../ui/Stack/Stack.tsx";
import { StatusPill } from "../ui/StatusPill/StatusPill.tsx";
import { Stepper } from "../ui/Stepper/Stepper.tsx";
import { Heading, Text } from "../ui/Text/Text.tsx";

import type { Props, PublicationList, PublicationNotice } from "./publicationProps.ts";

const registerLabel = "公開する";
const unregisterLabel = "解除する";
const undoLabel = "元に戻す";
const publicNameLabel = "公開名";
const newTitle = "公開を登録";
const listTitle = "公開サービス";
const heldTitle = "保留中の公開名";
const cookieNotice =
  "公開名どうしはブラウザーでは同じサイトとして扱われます。Cookie は他の公開名に送られないよう、公開名ごとに設定してください。";
const propagationNotice = "公開したばかりの名前は、つながるまで最大 5 分かかる場合があります。";
const listEmpty = {
  body: "VM のサービスを公開すると、ここに表示されます。",
  title: "公開サービスはありません。",
};
const labels = {
  failed: { label: "失敗", tone: "error" },
  pending: { label: "準備中", tone: "running" },
  ready: { label: "利用可能", tone: "ok" },
} as const;

const PublicationRows = ({
  list,
  blocked,
}: {
  readonly list: PublicationList;
  readonly blocked: boolean;
}): ReactElement | undefined => {
  if (list.status !== "ready") {
    return undefined;
  }

  return (
    <Stack>
      {list.rows.map((row) => (
        <Card key={row.id}>
          <Row align="between">
            <Stack gap="small">
              <Text variant="strong">{row.name}</Text>
              <Text>{row.target}</Text>
            </Stack>
            <StatusPill {...labels[row.status]} />
            <Button
              aria-label={`${row.name} を解除する`}
              disabled={blocked}
              onClick={row.onRemove}
              variant="danger-text"
            >
              {unregisterLabel}
            </Button>
          </Row>
        </Card>
      ))}
    </Stack>
  );
};

const ScreenNotice = ({
  notice,
}: {
  readonly notice: PublicationNotice | undefined;
}): ReactElement | undefined => {
  if (notice?.kind === "success" && notice.onUndo !== undefined) {
    return (
      <Notice
        actions={
          <Button onClick={notice.onUndo} variant="on-tint">
            {undoLabel}
          </Button>
        }
        title={notice.title}
        tone="success"
      />
    );
  }
  if (notice !== undefined) {
    return <Notice title={notice.title} tone={notice.kind} />;
  }
  return undefined;
};

const RegistrationForm = ({
  fields,
  errors,
  onChange,
  vmOptions,
  onRegister,
  blocked,
}: Pick<Props, "fields" | "errors" | "onChange" | "vmOptions" | "onRegister"> & {
  readonly blocked: boolean;
}): ReactElement => {
  const submit = (event: FormEvent<HTMLFormElement>): void => {
    event.preventDefault();
    if (!blocked) {
      onRegister();
    }
  };
  const setPublicName = (value: string): void => onChange("publicName", value);
  const setInstance = (value: string): void => onChange("instanceId", value);
  const setPort = (value: string): void => onChange("port", value);
  const options = [{ label: "対象 VM を選択", value: "" }, ...vmOptions];

  return (
    <form onSubmit={submit}>
      <Stack>
        <Field error={errors.publicName} label={publicNameLabel}>
          <TextInput
            disabled={blocked}
            onChange={setPublicName}
            required={true}
            value={fields.publicName}
          />
        </Field>
        <Field error={errors.instanceId} label="対象 VM">
          <Select
            disabled={blocked}
            onChange={setInstance}
            options={options}
            required={true}
            value={fields.instanceId}
          />
        </Field>
        <Field
          error={errors.port}
          hint="VM のアプリが待ち受けるポート番号を入力してください。"
          label="ポート"
        >
          <TextInput
            disabled={blocked}
            inputMode="numeric"
            onChange={setPort}
            required={true}
            value={fields.port}
          />
        </Field>
        <div>
          <Button disabled={blocked || vmOptions.length === 0} submit={true}>
            {registerLabel}
          </Button>
        </div>
      </Stack>
    </form>
  );
};

const PublicationsPresentational = (props: Props): ReactElement => {
  const { ownerLabel, list, lending, busy, heldNames, notice, progress, onRetry } = props;
  const blocked =
    busy || lending !== "active" || list.status === "loading" || list.status === "error";
  let listError = "公開サービスを読み込めませんでした。";
  if (list.status === "error") {
    listError = list.message;
  }

  return (
    <Stack gap="large">
      <PageHeader owner={ownerLabel} title="Web で公開" />
      {lending === "paused" && (
        <Notice title="貸出は一時停止中です。表示だけ確認できます。" tone="warn" />
      )}
      <ScreenNotice notice={notice} />
      {progress !== undefined && <Stepper label="公開登録の進み具合" steps={progress} />}
      <Stack>
        <Heading level={2}>{listTitle}</Heading>
        <ListState
          empty={listEmpty}
          error={{ message: listError, onRetry }}
          loadingLabel="公開サービスを読み込み中"
          status={list.status}
        >
          <PublicationRows blocked={blocked} list={list} />
        </ListState>
      </Stack>
      {heldNames !== undefined && heldNames.length > 0 && (
        <Stack>
          <Heading level={2}>{heldTitle}</Heading>
          <Card>
            <Stack gap="small">
              {heldNames.map((name) => (
                <Text key={name}>{name}</Text>
              ))}
            </Stack>
          </Card>
        </Stack>
      )}
      <Stack>
        <Heading level={2}>{newTitle}</Heading>
        <Card>
          <RegistrationForm
            blocked={blocked}
            errors={props.errors}
            fields={props.fields}
            onChange={props.onChange}
            onRegister={props.onRegister}
            vmOptions={props.vmOptions}
          />
        </Card>
      </Stack>
      <Text variant="muted">{propagationNotice}</Text>
      <Text variant="muted">{cookieNotice}</Text>
    </Stack>
  );
};

export { PublicationsPresentational };
