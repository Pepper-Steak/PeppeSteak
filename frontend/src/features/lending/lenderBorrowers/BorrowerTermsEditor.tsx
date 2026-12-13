// biome-ignore-all lint/security/noSecrets: 日本語の画面表示で秘密情報ではない。
import type { ReactElement, SubmitEvent } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Row, Stack } from "../../../components/ui/Stack/Stack.tsx";
import type { LendingTermsField } from "../lendingTerms.ts";
import type { Editor } from "./borrowerTermsView.ts";
import "./BorrowerTermsEditor.css";

const saveLabel = "期限と上限を保存";
const refreshLabel = "最新の値を読み込む";
const fields: readonly { readonly key: LendingTermsField; readonly label: string }[] = [
  { key: "expiresOn", label: "期限（日付）" },
  { key: "cpuCores", label: "vCPU（コア）" },
  { key: "memoryGiB", label: "メモリ（GiB）" },
  { key: "storageGiB", label: "ディスク（GiB）" },
  { key: "instanceCount", label: "VM（台）" },
  { key: "publicNameCount", label: "公開名（件）" },
];

const TermFields = ({ editor }: { readonly editor: Editor }): ReactElement => (
  <div className="ps-borrower-terms__fields">
    {fields.map(({ key, label }) => {
      const onChange = (value: string): void => editor.change(key, value);
      return (
        <Field error={editor.errors[key]} key={key} label={label}>
          <TextInput disabled={editor.busy} onChange={onChange} value={editor.input[key]} />
        </Field>
      );
    })}
  </div>
);

const TermsNotice = ({ editor }: { readonly editor: Editor }): ReactElement | undefined => {
  if (editor.message !== undefined) {
    return (
      <Notice
        actions={
          <Button onClick={editor.refresh} variant="on-tint">
            {refreshLabel}
          </Button>
        }
        title={editor.message}
        tone="error"
      />
    );
  }
  if (editor.undo !== undefined) {
    return (
      <Notice
        key={editor.undo.until}
        title="貸出条件を保存しました。"
        tone="success"
        undo={{ onUndo: editor.undo.run }}
      />
    );
  }
  if (editor.didUndo) {
    return <Notice title="変更を元に戻しました。" tone="success" />;
  }
  return undefined;
};

const BorrowerTermsEditor = ({ editor }: { readonly editor: Editor }): ReactElement => {
  const submit = (event: SubmitEvent<HTMLFormElement>): void => {
    event.preventDefault();
    editor.save();
  };
  return (
    <Section
      description="期限を変更すると、その日の終わり（日本時間）まで貸し出します。"
      title="期限と上限"
    >
      <Stack>
        <TermsNotice editor={editor} />
        <Card>
          <form noValidate={true} onSubmit={submit}>
            <Stack>
              <TermFields editor={editor} />
              <Row>
                <Button busy={editor.busy} submit={true} variant="primary">
                  {saveLabel}
                </Button>
              </Row>
            </Stack>
          </form>
        </Card>
      </Stack>
    </Section>
  );
};

export { BorrowerTermsEditor };
