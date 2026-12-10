import type { ReactElement } from "react";
import { Button } from "../../ui/Button/Button.tsx";
import { Card, Section } from "../../ui/Card/Card.tsx";
import { type Choice, ChoiceGroup } from "../../ui/ChoiceGroup/ChoiceGroup.tsx";
import { Field } from "../../ui/Field/Field.tsx";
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
  readonly presets: readonly Choice[];
  /** 選択したひな型の期限と上限は呼び出し側で各欄へ反映する。 */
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

type Draft =
  | { readonly kind: "none" }
  | {
      readonly kind: "leaving";
      readonly onContinue: () => void;
      readonly onDiscardAndLeave: () => void;
    }
  | {
      readonly kind: "restored";
      readonly restoredAt: string;
      readonly onClear: () => void;
    };

interface Props {
  readonly draft: Draft;
  readonly form: FormFields;
  readonly busy: boolean;
  readonly state: ViewState;
}

const labels: Readonly<Record<FieldName, string>> = {
  displayName: "誰に渡すかのメモ",
  expiresAt: "貸出の期限",
  cpuCores: "CPU コア数",
  // biome-ignore lint/security/noSecrets: フォームの項目名であり、秘密情報ではない。
  memoryMiB: "メモリ（GiB）",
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

const continueLabel = "入力を続ける";
const discardLabel = "下書きを捨てて移動";
const discardWarning = "移動すると、入力の下書きが消えます。";
const clearLabel = "下書きを消す";
const adjustLabel = "上限を調整する";
const presetHint = "選ぶと期限と上限が入ります。あとから数字を直せます。";

const DraftNotice = ({ draft }: { readonly draft: Draft }): ReactElement | undefined => {
  switch (draft.kind) {
    case "none":
      return undefined;
    case "leaving":
      return (
        <Notice
          actions={
            <Stack>
              <Button onClick={draft.onContinue}>{continueLabel}</Button>
              <Button onClick={draft.onDiscardAndLeave}>{discardLabel}</Button>
            </Stack>
          }
          title="画面を離れますか？"
          tone="warn"
        >
          {discardWarning}
        </Notice>
      );
    case "restored":
      return (
        <Notice
          actions={<Button onClick={draft.onClear}>{clearLabel}</Button>}
          title="入力の下書きを復元しました。"
          tone="note"
        >
          {`復元日時: ${draft.restoredAt}`}
        </Notice>
      );
    default:
      throw new Error("Unsupported draft state");
  }
};

const mibPerGib = 1024;
const toMiB = (value: string): string => {
  if (value === "") {
    return "";
  }
  return String(Number(value) * mibPerGib);
};

const toGiB = (value: string): string => {
  if (value === "") {
    return "";
  }
  return String(Number(value) / mibPerGib);
};

const memoryInput = (control: FormControl): FormControl => ({
  error: control.error,
  setValue: (value: string): void => control.setValue(toMiB(value)),
  value: toGiB(control.value),
});

const fieldStep = (field: FieldName): "any" | undefined => {
  if (field === "memoryMiB") {
    return "any";
  }
  return undefined;
};

const fieldType = (field: FieldName): "date" | "number" | "text" => {
  switch (field) {
    case "expiresAt":
      return "date";
    case "memoryMiB":
      return "number";
    default:
      return "text";
  }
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
      step={fieldStep(field)}
      type={fieldType(field)}
      value={control.value}
    />
  </Field>
);

const resourceControl = (field: FieldName, form: FormFields): FormControl => {
  if (field === "memoryMiB") {
    return memoryInput(form.fields.memoryMiB);
  }
  return form.fields[field];
};

const ResourceFields = ({
  form,
  disabled,
}: {
  readonly form: FormFields;
  readonly disabled: boolean;
}): ReactElement => {
  const fields = resourceFields.map((field) => (
    <InputField
      control={resourceControl(field, form)}
      disabled={disabled}
      field={field}
      key={field}
    />
  ));
  if (form.preset === "custom") {
    return <Stack>{fields}</Stack>;
  }
  const hasError = resourceFields.some((field) => form.fields[field].error !== undefined);
  return (
    <details key={form.preset} open={hasError || undefined}>
      <summary>{adjustLabel}</summary>
      <Stack>{fields}</Stack>
    </details>
  );
};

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
        <ChoiceGroup
          choices={form.presets}
          disabled={disabled}
          legend="使いみちのひな型"
          onChange={form.onPresetChange}
          value={form.preset}
        />
        <Text variant="muted">{presetHint}</Text>
        <InputField
          control={form.fields.displayName}
          disabled={disabled || identityLocked}
          field="displayName"
        />
        <InputField control={form.fields.expiresAt} disabled={disabled} field="expiresAt" />
        <ResourceFields disabled={disabled} form={form} />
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
const oneTime = "招待リンクは一度だけ使えます。発行から 72 時間で失効します。";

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
