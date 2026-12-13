import type { ReactElement } from "react";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ChoiceGroup } from "../../../components/ui/ChoiceGroup/ChoiceGroup.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import {
  type FieldName,
  hints,
  labels,
  placeholders,
  resourceFields,
} from "./registrationFields.ts";
import type { FormControl, FormFields } from "./registrationTypes.ts";

const adjustLabel = "上限を調整する";
const presetHint = "選ぶと期限と上限が入ります。あとから数字を直せます。";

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

export { BorrowerFields as BorrowerFieldsPresentational };
