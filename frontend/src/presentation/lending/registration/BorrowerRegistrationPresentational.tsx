import type { ReactElement } from "react";
import { Button } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { Field } from "../../ui/Field/Field.tsx";
import { Select, type SelectOption } from "../../ui/Field/Select.tsx";
import { TextInput } from "../../ui/Field/TextInput.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { PageHeader } from "../../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../ui/Stack/Stack.tsx";
import { Text } from "../../ui/Text/Text.tsx";

type FieldName =
  | "displayName"
  | "expiresAt"
  | "cpuCores"
  | "memoryMiB"
  | "storageGiB"
  | "instanceCount"
  | "publicNameCount";

interface FormControl {
  readonly value: string;
  readonly setValue: (value: string) => void;
  readonly error?: string | undefined;
}

interface FormFields {
  readonly fields: Readonly<Record<FieldName, FormControl>>;
  readonly preset: string;
  readonly onPresetChange: (value: string) => void;
}

interface LinkProps {
  readonly invitationUrl: string;
  readonly expiresAt: string;
  readonly onCopy: () => void;
}

type ViewState =
  | { readonly kind: "editing"; readonly onRegister: () => void }
  | { readonly kind: "complete"; readonly link: LinkProps }
  | { readonly kind: "lending-rejected"; readonly link: LinkProps; readonly onRetry: () => void }
  | {
      readonly kind: "verify-lending";
      readonly link: LinkProps;
      readonly onFindLending: () => void;
    }
  | { readonly kind: "verify-user"; readonly onFindUser: () => void };

interface Props {
  readonly draft: "none" | "leaving" | "restored";
  readonly form: FormFields;
  readonly busy: boolean;
  readonly state: ViewState;
}

const presets: readonly SelectOption[] = [
  { label: "授業の課題用", value: "class" },
  { label: "研究用", value: "research" },
  { label: "自分で決める", value: "custom" },
];

const labels: Readonly<Record<FieldName, string>> = {
  displayName: "誰に渡すかのメモ",
  expiresAt: "貸出の期限",
  cpuCores: "CPU コア数",
  memoryMiB: "メモリ (MiB)",
  storageGiB: "ディスク (GiB)",
  instanceCount: "VM 台数",
  publicNameCount: "公開名の数",
};

const resourceFields: readonly FieldName[] = [
  "cpuCores",
  "memoryMiB",
  "storageGiB",
  "instanceCount",
  "publicNameCount",
];

const draftText = {
  leaving: "入力の下書きを残して画面を離れます。",
  restored: "入力の下書きを復元しました。",
};

const DraftNotice = ({ draft }: { readonly draft: Props["draft"] }): ReactElement | undefined => {
  if (draft === "none") {
    return undefined;
  }
  return <Notice title={draftText[draft]} tone="note" />;
};

const InputField = ({
  field,
  control,
  disabled,
}: {
  readonly field: FieldName;
  readonly control: FormControl;
  readonly disabled: boolean;
}): ReactElement => (
  <Field error={control.error} label={labels[field]}>
    <TextInput
      disabled={disabled}
      onChange={control.setValue}
      required={true}
      value={control.value}
    />
  </Field>
);

const BorrowerFields = ({
  form,
  disabled,
  identityLocked,
}: {
  readonly form: FormFields;
  readonly disabled: boolean;
  readonly identityLocked: boolean;
}): ReactElement => (
  <Section title="登録内容">
    <Card>
      <Stack>
        <Field label="使いみちのひな型">
          <Select
            disabled={disabled}
            onChange={form.onPresetChange}
            options={presets}
            value={form.preset}
          />
        </Field>
        <InputField
          control={form.fields.displayName}
          disabled={disabled || identityLocked}
          field="displayName"
        />
        <InputField control={form.fields.expiresAt} disabled={disabled} field="expiresAt" />
        {resourceFields.map((field) => (
          <InputField control={form.fields[field]} disabled={disabled} field={field} key={field} />
        ))}
      </Stack>
    </Card>
  </Section>
);

const copyLabel = "リンクをコピー";
const registerLabel = "借り手を登録して貸し出す";
const retryLabel = "貸出だけやり直す";
const findUserLabel = "利用者の一覧を確認する";
const findLendingLabel = "貸出の一覧を確認する";
const expiration = "失効日時";
const oneTime = "招待リンクは一度だけ使えます。発行から72時間で失効します。";

const InviteLink = ({ invitationUrl, expiresAt, onCopy }: LinkProps): ReactElement => (
  <Section title="招待リンク">
    <Stack>
      <Text variant="code">{invitationUrl}</Text>
      <Text>{`${expiration}: ${expiresAt}`}</Text>
      <Text variant="muted">{oneTime}</Text>
      <Button onClick={onCopy}>{copyLabel}</Button>
    </Stack>
  </Section>
);

const RegistrationResult = ({ state, busy }: Pick<Props, "state" | "busy">): ReactElement => {
  switch (state.kind) {
    case "editing":
      return (
        <Button busy={busy} onClick={state.onRegister} variant="primary">
          {registerLabel}
        </Button>
      );
    case "complete":
      return (
        <Stack>
          <Notice title="借り手を登録し、貸出を作成しました。" tone="success" />
          <InviteLink {...state.link} />
        </Stack>
      );
    case "lending-rejected":
      return (
        <Stack>
          <Notice
            title="招待は発行済みです。入力を直し、貸出だけやり直してください。"
            tone="error"
          />
          <InviteLink {...state.link} />
          <Button busy={busy} onClick={state.onRetry}>
            {retryLabel}
          </Button>
        </Stack>
      );
    case "verify-lending":
      return (
        <Stack>
          <Notice
            title="貸出の結果は確認できませんでした。再試行の前に貸出の一覧を確認してください。"
            tone="warn"
          />
          <InviteLink {...state.link} />
          <Button onClick={state.onFindLending}>{findLendingLabel}</Button>
        </Stack>
      );
    case "verify-user":
      return (
        <Stack>
          <Notice
            title="登録の結果は確認できませんでした。再試行の前に利用者の一覧を確認してください。"
            tone="warn"
          />
          <Button onClick={state.onFindUser}>{findUserLabel}</Button>
        </Stack>
      );
    default:
      throw new Error("Unsupported registration state");
  }
};

const BorrowerRegistrationPresentational = ({ draft, form, state, busy }: Props): ReactElement => (
  <Stack gap="large">
    <PageHeader title="借り手の登録" />
    <DraftNotice draft={draft} />
    <BorrowerFields
      disabled={busy || (state.kind !== "editing" && state.kind !== "lending-rejected")}
      form={form}
      identityLocked={state.kind !== "editing"}
    />
    <RegistrationResult busy={busy} state={state} />
  </Stack>
);

export { BorrowerRegistrationPresentational };
