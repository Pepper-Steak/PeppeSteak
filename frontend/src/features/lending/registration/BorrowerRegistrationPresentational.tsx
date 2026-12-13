import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { type Choice, ChoiceGroup } from "../../../components/ui/ChoiceGroup/ChoiceGroup.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { assertNever } from "../../../lib/assertNever.ts";
import type { RegistrationDraftNotice } from "./registrationDraftNotice.ts";
import {
  type FieldName,
  handOver,
  hints,
  labels,
  oneTime,
  placeholders,
  resourceFields,
} from "./registrationFields.ts";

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
  | {
      readonly kind: "lending-rejected";
      readonly link: LinkProps;
      readonly onRetry: () => void;
      /** どの欄にも結び付かない失敗の理由。欄のエラーは各欄に出す。 */
      readonly reason?: string | undefined;
    }
  | {
      readonly kind: "verify-lending";
      readonly link: LinkProps;
      readonly onFindLending: () => void;
    }
  | { readonly kind: "verify-user"; readonly onFindUser: () => void };

interface Props {
  readonly draft: RegistrationDraftNotice;
  readonly form: FormFields;
  readonly busy: boolean;
  readonly state: ViewState;
}

const continueLabel = "入力を続ける";
const discardLabel = "下書きを捨てて移動";
const discardWarning = "移動すると、入力が消えます。";
const keepLabel = "下書きを残して移動";
const keepWarning = "貸出条件だけを下書きに残せます。相手のメモは残りません。";
const savedAtLabel = "保存日時: ";
const clearLabel = "下書きを消す";
const adjustLabel = "上限を調整する";
const presetHint = "選ぶと期限と上限が入ります。あとから数字を直せます。";

const DraftNotice = ({
  draft,
}: {
  readonly draft: RegistrationDraftNotice;
}): ReactElement | undefined => {
  switch (draft.kind) {
    case "none":
      return undefined;
    case "leaving":
      return (
        <Notice
          actions={
            <Stack>
              <Button onClick={draft.onContinue}>{continueLabel}</Button>
              {draft.onKeepAndLeave !== undefined && (
                <Button onClick={draft.onKeepAndLeave}>{keepLabel}</Button>
              )}
              <Button onClick={draft.onDiscardAndLeave}>{discardLabel}</Button>
            </Stack>
          }
          title="画面を離れますか？"
          tone="warn"
        >
          {draft.onKeepAndLeave === undefined && discardWarning}
          {draft.onKeepAndLeave !== undefined && keepWarning}
        </Notice>
      );
    case "restored":
      return (
        <Notice
          actions={<Button onClick={draft.onClear}>{clearLabel}</Button>}
          title="入力の下書きを復元しました。"
          tone="note"
        >
          {savedAtLabel}
          <DateTime now={draft.now} value={draft.savedAt} />
        </Notice>
      );
    default:
      return assertNever(draft, "下書きの状態");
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
  <Field error={control.error} hint={hints[field]} label={labels[field]}>
    <TextInput
      disabled={disabled}
      onChange={control.setValue}
      placeholder={placeholders[field]}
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
const registerLabel = "借り手を登録";
const retryLabel = "貸出だけやり直す";
const findUserLabel = "利用者の一覧を確認する";
const findLendingLabel = "貸出の一覧を確認する";
const expiration = "失効日時";

const InviteLink = ({ invitationUrl, expiresAt, onCopy }: LinkProps): ReactElement => (
  <Section title="招待リンク">
    <Stack>
      <Text variant="code">{invitationUrl}</Text>
      <Text>{`${expiration}: ${expiresAt}`}</Text>
      <Text variant="muted">{oneTime}</Text>
      <Text variant="muted">{handOver}</Text>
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
          <Notice title="招待は発行済みです。入力を直し、貸出だけやり直してください。" tone="error">
            {state.reason}
          </Notice>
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
      return assertNever(state, "登録の状態");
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
