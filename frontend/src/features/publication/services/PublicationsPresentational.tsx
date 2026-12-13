import type { ReactElement, SubmitEvent } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card } from "../../../components/ui/Card/Card.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { Select } from "../../../components/ui/Field/Select.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { ListState } from "../../../components/ui/ListState/ListState.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { StatusPill } from "../../../components/ui/StatusPill/StatusPill.tsx";
import { Stepper } from "../../../components/ui/Stepper/Stepper.tsx";
import { Heading, Text } from "../../../components/ui/Text/Text.tsx";

import type {
  HeldName,
  Props,
  PublicationList,
  PublicationNotice,
  PublicationRow,
} from "./publicationProps.ts";

const registerLabel = "公開を登録";
const unregisterLabel = "解除";
const publicNameLabel = "公開名";
const newTitle = "公開名を登録";
const listTitle = "公開サービス";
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

const PublicationName = ({ row }: { readonly row: PublicationRow }): ReactElement => {
  if (row.url === undefined) {
    return <Text variant="strong">{row.name}</Text>;
  }
  return (
    <a href={row.url} rel="noreferrer" target="_blank">
      {row.url}
    </a>
  );
};

const copyLabel = "URL をコピー";
const reuseLabel = "再登録";

const heldAction =
  (onReuse: (name: string) => void, name: string): (() => void) =>
  (): void =>
    onReuse(name);

const currentRows = (list: PublicationList): readonly PublicationRow[] => {
  if (list.status === "ready") {
    return list.rows;
  }
  return [];
};

const PublicationRows = ({
  list,
  blocked,
  heldNames,
  onReuse,
}: {
  readonly list: PublicationList;
  readonly blocked: boolean;
  readonly heldNames: readonly HeldName[];
  readonly onReuse: (name: string) => void;
}): ReactElement => {
  const rows = currentRows(list);

  return (
    <Stack>
      {rows.map((row) => (
        <Card key={row.id}>
          <Row align="between">
            <Stack gap="small">
              <PublicationName row={row} />
              {row.onCopyUrl !== undefined && (
                <Button
                  aria-label={`${row.name} の URL をコピー`}
                  onClick={row.onCopyUrl}
                  variant="text"
                >
                  {copyLabel}
                </Button>
              )}
              <Text>{row.target}</Text>
            </Stack>
            <StatusPill {...labels[row.status]} />
            <Button
              aria-label={`${row.name} を解除`}
              disabled={blocked}
              onClick={row.onRemove}
              variant="danger-text"
            >
              {unregisterLabel}
            </Button>
          </Row>
        </Card>
      ))}
      {heldNames.map(({ name, releasedOn }) => (
        <Card key={`held:${name}`}>
          <Row align="between">
            <Stack gap="small">
              <Text variant="strong">{name}</Text>
              {releasedOn !== undefined && <Text variant="muted">{`${releasedOn} に解除`}</Text>}
            </Stack>
            <StatusPill label="保留中" tone="off" />
            <Button
              aria-label={`${name} を再登録`}
              disabled={blocked}
              onClick={heldAction(onReuse, name)}
            >
              {reuseLabel}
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
    return <Notice title={notice.title} tone="success" undo={{ onUndo: notice.onUndo }} />;
  }
  if (notice !== undefined) {
    return <Notice title={notice.title} tone={notice.kind} />;
  }
  return undefined;
};

const suffixHint = (suffix: string | undefined): string | undefined => {
  if (suffix !== undefined) {
    return `公開名の後ろに ${suffix} が付きます。`;
  }
  return undefined;
};

const RegistrationForm = ({
  fields,
  errors,
  publicSuffix,
  onChange,
  onPublicNameBlur,
  vmOptions,
  onRegister,
  blocked,
}: Pick<
  Props,
  | "fields"
  | "errors"
  | "publicSuffix"
  | "onChange"
  | "onPublicNameBlur"
  | "vmOptions"
  | "onRegister"
> & {
  readonly blocked: boolean;
}): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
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
        <Field error={errors.publicName} hint={suffixHint(publicSuffix)} label={publicNameLabel}>
          <TextInput
            disabled={blocked}
            onBlur={onPublicNameBlur}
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

const publicationListStatus = (
  list: PublicationList,
  held: readonly HeldName[],
): PublicationList["status"] => {
  if (list.status === "empty" && held.length > 0) {
    return "ready";
  }
  return list.status;
};

const PublicationsPresentational = (props: Props): ReactElement => {
  const { ownerLabel, list, lending, busy, heldNames, notice, progress, onRetry } = props;
  const held = heldNames ?? [];
  const listStatus = publicationListStatus(list, held);
  const reuse = (name: string): void => props.onChange("publicName", name);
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
      <ScreenNotice notice={props.copyNotice} />
      {progress !== undefined && <Stepper label="公開登録の進み具合" steps={progress} />}
      <Stack>
        <Heading level={2}>{listTitle}</Heading>
        <ListState
          empty={listEmpty}
          error={{ message: listError, onRetry }}
          loadingLabel="公開サービスを読み込み中"
          status={listStatus}
        >
          <PublicationRows blocked={blocked} heldNames={held} list={list} onReuse={reuse} />
        </ListState>
      </Stack>
      <Stack>
        <Heading level={2}>{newTitle}</Heading>
        <Card>
          <RegistrationForm
            blocked={blocked}
            errors={props.errors}
            fields={props.fields}
            onChange={props.onChange}
            onPublicNameBlur={props.onPublicNameBlur}
            onRegister={props.onRegister}
            publicSuffix={props.publicSuffix}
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
