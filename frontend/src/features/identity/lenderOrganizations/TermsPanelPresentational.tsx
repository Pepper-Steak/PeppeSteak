// biome-ignore-all lint/security/noSecrets: 画面に出す欄の名前と例で、秘密情報ではない。
import type { ReactElement, SubmitEvent } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ChoiceGroup } from "../../../components/ui/ChoiceGroup/ChoiceGroup.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { FormStack } from "../../../components/ui/FormStack/FormStack.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import type {
  GoogleAccountMode,
  GoogleSettings,
  LendingTermsField,
  LendingTermsFormProps,
  SettingsPanel,
  TermsPanel,
} from "./lenderOrganizationTypes.ts";
import "./LenderOrganizations.css";

type ApprovePanel = Extract<TermsPanel, { readonly kind: "approve" }>;

const termFields: readonly {
  readonly field: LendingTermsField;
  readonly label: string;
  readonly placeholder: string;
}[] = [
  { field: "cpuCores", label: "vCPU", placeholder: "例: 4" },
  { field: "memoryGiB", label: "メモリ（GiB）", placeholder: "例: 8" },
  { field: "storageGiB", label: "ディスク（GiB）", placeholder: "例: 100" },
  { field: "instanceCount", label: "VM 数", placeholder: "例: 4" },
  { field: "publicNameCount", label: "公開名", placeholder: "例: 2" },
];
const googleChoices = [
  {
    body: "招待リンクか GitHub のユーザー名で加えた人だけが入れます。",
    title: "招待した人だけ",
    value: "invited_only",
  },
  {
    body: "そのドメインの Google アカウントは、招待なしで加われます。",
    title: "Workspace 全体",
    value: "workspace",
  },
] as const;
const creationChoices = [
  {
    body: "既定。「Workspace 全体」から入った人は、組織を作れません。",
    title: "作れない",
    value: "no",
  },
  {
    body: "「Workspace 全体」から入った人も、組織を申請できます。",
    title: "作れる",
    value: "yes",
  },
] as const;
const approveLabel: string = "承認";
const rejectLabel = "却下";
const lendLabel: string = "貸出を付ける";
const closeLabel = "閉じる";

const isMode = (value: string): value is GoogleAccountMode =>
  value === "invited_only" || value === "workspace";

const TermsFields = ({ form }: { readonly form: LendingTermsFormProps }): ReactElement => {
  const change =
    (field: LendingTermsField): ((value: string) => void) =>
    (value: string): void =>
      form.onChange({ ...form.terms, [field]: value });
  return (
    <>
      <div className="ps-lender-orgs__terms">
        {termFields.map(({ field, label, placeholder }) => (
          <Field error={form.errors[field]} key={field} label={label}>
            <TextInput
              inputMode="numeric"
              onChange={change(field)}
              placeholder={placeholder}
              value={form.terms[field]}
            />
          </Field>
        ))}
      </div>
      <Field
        error={form.errors.expiresOn}
        hint="その日の終わり（日本時間）まで貸し出します。"
        label="期限"
      >
        <TextInput
          mono={true}
          onChange={change("expiresOn")}
          placeholder="例: 2027-03-31"
          value={form.terms.expiresOn}
        />
      </Field>
    </>
  );
};

const GoogleFields = ({ google }: { readonly google: GoogleSettings }): ReactElement => {
  const changeMode = (value: string): void => {
    if (isMode(value)) {
      google.onModeChange(value);
    }
  };
  const changeCanCreate = (value: string): void => google.onCanCreateChange(value === "yes");
  let creation = "no";
  if (google.canCreate) {
    creation = "yes";
  }
  return (
    <>
      <ChoiceGroup
        choices={googleChoices}
        legend="Google のアカウントの扱い"
        onChange={changeMode}
        value={google.mode}
      />
      <WorkspaceDomain google={google} />
      <ChoiceGroup
        choices={creationChoices}
        legend="「Workspace 全体」から入った人が、組織を作れるか"
        onChange={changeCanCreate}
        value={creation}
      />
    </>
  );
};

const WorkspaceDomain = ({
  google,
}: {
  readonly google: GoogleSettings;
}): ReactElement | undefined => {
  if (google.mode !== "workspace") {
    return undefined;
  }
  return (
    <Field
      error={google.domainError}
      hint="そのドメインのアカウントは招待なしで加われます"
      label="Workspace のドメイン"
    >
      <TextInput
        mono={true}
        onChange={google.onDomainChange}
        placeholder="例: lab.example.ac.jp"
        value={google.domain}
      />
    </Field>
  );
};

const PanelError = ({
  message,
}: {
  readonly message: string | undefined;
}): ReactElement | undefined => {
  if (message === undefined) {
    return undefined;
  }
  return (
    <Notice title="完了できませんでした" tone="error">
      {message}
    </Notice>
  );
};

const RejectConfirm = ({ panel }: { readonly panel: ApprovePanel }): ReactElement | undefined => {
  if (!panel.rejection.confirming) {
    return undefined;
  }
  return (
    <ConfirmPanel
      busy={panel.rejection.busy}
      confirmLabel="却下する"
      facts={[
        { detail: `${panel.organization.name} の申請`, lost: true, term: "消えるもの" },
        { detail: "却下したことは監査の記録に残ります", term: "残るもの" },
      ]}
      onCancel={panel.rejection.onCancel}
      onConfirm={panel.rejection.onConfirm}
      title={`${panel.organization.name} の申請を却下しますか`}
    />
  );
};

const RejectButton = ({ panel }: { readonly panel: TermsPanel }): ReactElement | undefined => {
  if (panel.kind !== "approve") {
    return undefined;
  }
  return (
    <Button onClick={panel.rejection.onReject} variant="danger-text">
      {rejectLabel}
    </Button>
  );
};

const ApproveExtras = ({ panel }: { readonly panel: TermsPanel }): ReactElement | undefined => {
  if (panel.kind !== "approve") {
    return undefined;
  }
  return <GoogleFields google={panel.google} />;
};

const panelTitle = (panel: TermsPanel): string => {
  if (panel.kind === "approve") {
    return `${panel.organization.name} を承認する`;
  }
  return `${panel.organization.name} に貸出を付ける`;
};

const submitLabel = (panel: TermsPanel): string => {
  if (panel.kind === "approve") {
    return approveLabel;
  }
  return lendLabel;
};

const TermsPanelPresentational = ({ panel }: { readonly panel: TermsPanel }): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    panel.onSubmit();
  };
  return (
    <Section
      description="承認すると、続けて上限と期限を決めた貸出を付けます。"
      title={panelTitle(panel)}
    >
      <Stack>
        <PanelError message={panel.error} />
        <Card>
          <FormStack noValidate={true} onSubmit={submit}>
            <TermsFields form={panel.terms} />
            <ApproveExtras panel={panel} />
            <Row>
              <Button busy={panel.submitting} submit={true} variant="primary">
                {submitLabel(panel)}
              </Button>
              <RejectButton panel={panel} />
              <Button onClick={panel.onClose} variant="text">
                {closeLabel}
              </Button>
            </Row>
          </FormStack>
        </Card>
        <RejectSection panel={panel} />
      </Stack>
    </Section>
  );
};

const RejectSection = ({ panel }: { readonly panel: TermsPanel }): ReactElement | undefined => {
  if (panel.kind !== "approve") {
    return undefined;
  }
  return <RejectConfirm panel={panel} />;
};

const saveSettingsLabel = "設定を保存";
const SettingsPanelPresentational = ({
  panel,
}: {
  readonly panel: SettingsPanel;
}): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    panel.onSubmit();
  };
  return (
    <Section title={`${panel.organization.name} の Google の参加設定`}>
      <Stack>
        <PanelError message={panel.error} />
        <Card>
          <FormStack noValidate={true} onSubmit={submit}>
            <GoogleFields google={panel.google} />
            <Row>
              <Button busy={panel.submitting} submit={true} variant="primary">
                {saveSettingsLabel}
              </Button>
              <Button onClick={panel.onClose} variant="text">
                {closeLabel}
              </Button>
            </Row>
          </FormStack>
        </Card>
      </Stack>
    </Section>
  );
};

export { SettingsPanelPresentational, TermsPanelPresentational };
