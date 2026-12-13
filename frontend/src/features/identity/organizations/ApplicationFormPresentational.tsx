import type { ReactElement, SubmitEvent } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card } from "../../../components/ui/Card/Card.tsx";
import { ChoiceGroup } from "../../../components/ui/ChoiceGroup/ChoiceGroup.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { Textarea } from "../../../components/ui/Field/Textarea.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { FormStack } from "../../../components/ui/FormStack/FormStack.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { ApplicationFormProps, DraftNotice, GoogleAccountMode } from "./organizationTypes.ts";

const googleChoices = [
  {
    body: "招待リンクか GitHub のユーザー名で加えた人だけが入れます。",
    title: "招待した人だけ",
    value: "invited_only",
  },
  {
    body: "ドメインの Google アカウントは、招待なしで加われます。",
    title: "Workspace 全体",
    value: "workspace",
  },
] as const;
const googleHint = "最終的な扱いとドメインは、貸し手が承認のときに決めます。";
const submitLabel = "組織を申請";
const leavingBody =
  "このまま移動すると、入力した内容は下書きとして残ります。次に開いたときに戻せます。";
const restoredTitle = "前回の下書きを戻しました";
const clearDraftLabel = "下書きを消す";
const stayLabel = "入力を続ける";
const leaveLabel = "下書きを残して移動";
const discardLabel = "下書きを捨てて移動";

const isGoogleMode = (value: string): value is GoogleAccountMode =>
  value === "invited_only" || value === "workspace";

const DraftBanner = ({
  draft,
  now,
}: {
  readonly draft: DraftNotice;
  readonly now: Date;
}): ReactElement | undefined => {
  switch (draft.draft) {
    case "leaving":
      return (
        <Notice
          actions={
            <Row>
              <Button onClick={draft.onStay} variant="secondary">
                {stayLabel}
              </Button>
              <Button onClick={draft.onLeave} variant="text">
                {leaveLabel}
              </Button>
              <Button onClick={draft.onDiscard} variant="danger-text">
                {discardLabel}
              </Button>
            </Row>
          }
          title="入力中の組織の申請があります"
          tone="warn"
        >
          {leavingBody}
        </Notice>
      );
    case "restored":
      return (
        <Notice
          actions={
            <Button onClick={draft.onClear} variant="text">
              {clearDraftLabel}
            </Button>
          }
          title={restoredTitle}
          tone="note"
        >
          <DateTime now={now} value={draft.savedAt} />
        </Notice>
      );
    default:
      return undefined;
  }
};

const SubmitError = ({
  message,
}: {
  readonly message: string | undefined;
}): ReactElement | undefined => {
  if (message === undefined) {
    return undefined;
  }
  return (
    <Notice title="申請できませんでした" tone="error">
      {message}
    </Notice>
  );
};

const DomainField = ({
  form,
}: {
  readonly form: ApplicationFormProps;
}): ReactElement | undefined => {
  const change = (domain: string): void => form.onChange({ ...form.values, domain });
  if (form.values.googleMode !== "workspace") {
    return undefined;
  }
  return (
    <Field error={form.errors.domain} label="Workspace のドメイン">
      <TextInput
        mono={true}
        onChange={change}
        placeholder="例: lab.example.ac.jp"
        value={form.values.domain}
      />
    </Field>
  );
};

const ApplicationFields = ({ form }: { readonly form: ApplicationFormProps }): ReactElement => {
  const changeName = (name: string): void => form.onChange({ ...form.values, name });
  const changePurpose = (purpose: string): void => form.onChange({ ...form.values, purpose });
  const changeMode = (mode: string): void => {
    if (isGoogleMode(mode)) {
      form.onChange({ ...form.values, googleMode: mode });
    }
  };
  return (
    <>
      <Field error={form.errors.name} label="組織の名前">
        <TextInput
          maxLength={64}
          onChange={changeName}
          placeholder="例: ml-lab"
          value={form.values.name}
        />
      </Field>
      <Field error={form.errors.purpose} label="目的">
        <Textarea
          maxLength={500}
          onChange={changePurpose}
          placeholder="例: 研究室で機械学習の実験に使う"
          rows={3}
          value={form.values.purpose}
        />
      </Field>
      <ChoiceGroup
        choices={googleChoices}
        legend="Google のアカウントの扱い（希望）"
        onChange={changeMode}
        value={form.values.googleMode}
      />
      <DomainField form={form} />
    </>
  );
};

const ApplicationFormPresentational = ({
  form,
  now,
}: {
  readonly form: ApplicationFormProps;
  readonly now: Date;
}): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    form.onSubmit();
  };
  return (
    <Stack>
      <DraftBanner draft={form.draft} now={now} />
      <SubmitError message={form.submitError} />
      <Card>
        <FormStack noValidate={true} onSubmit={submit}>
          <ApplicationFields form={form} />
          <Text variant="muted">{googleHint}</Text>
          <Button busy={form.submitting} submit={true} variant="primary">
            {submitLabel}
          </Button>
        </FormStack>
      </Card>
    </Stack>
  );
};

export { ApplicationFormPresentational };
