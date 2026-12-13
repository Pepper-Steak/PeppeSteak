import { type ChangeEvent, type ReactElement, type SubmitEvent, useEffect, useRef } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card } from "../../../components/ui/Card/Card.tsx";
import { Field } from "../../../components/ui/Field/Field.tsx";
import { Textarea } from "../../../components/ui/Field/Textarea.tsx";
import { TextInput } from "../../../components/ui/Field/TextInput.tsx";
import { FormStack } from "../../../components/ui/FormStack/FormStack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import type { SshPublicKeyFile } from "../sshKeys.ts";
import type { SshKeyFormProps } from "./sshKeysTypes.ts";
import "./SshKeys.css";

const filePickerLabel = "ファイルから選ぶ";
const filePickerHint = "id_ed25519.pub を選ぶと、中身を読み込みます";
const registerButtonLabel = "鍵を登録";
const nameHint = "端末が分かる名前を付けてください。例: desktop";
const publicKeyHint =
  "ssh-ed25519 の公開鍵を貼り付けるか、.pub ファイルを選んでください。秘密鍵は登録しません。";
const publicKeyPlaceholder = "ssh-ed25519 AAAA… で始まる 1 行";

const handleFileChange = async (
  event: ChangeEvent<HTMLInputElement>,
  onFileSelected: (file: SshPublicKeyFile) => Promise<void>,
): Promise<void> => {
  const input = event.currentTarget;
  const file = input.files?.[0];
  if (file !== undefined) {
    await onFileSelected(file);
  }
  input.value = "";
};

const handleFormSubmit = (event: SubmitEvent<HTMLFormElement>, onRegister: () => void): void => {
  event.preventDefault();
  onRegister();
};

const filePickerDescription = (fileName: string | undefined): string => fileName ?? filePickerHint;

const KeyRegistrationForm = (props: SshKeyFormProps): ReactElement => {
  const nameRef = useRef<HTMLInputElement>(null);
  const publicKeyRef = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    if (props.nameError !== undefined) {
      nameRef.current?.focus();
    } else if (props.publicKeyError !== undefined) {
      publicKeyRef.current?.focus();
    }
  }, [props.nameError, props.publicKeyError]);
  const submit = (event: SubmitEvent<HTMLFormElement>): void =>
    handleFormSubmit(event, props.onRegister);
  const selectFile = async (event: ChangeEvent<HTMLInputElement>): Promise<void> =>
    handleFileChange(event, props.onFileSelected);

  return (
    <Card>
      <FormStack onSubmit={submit}>
        <Field error={props.nameError} hint={nameHint} label="名前">
          <TextInput
            onChange={props.onNameChange}
            placeholder="例: desktop"
            ref={nameRef}
            required={true}
            value={props.name}
          />
        </Field>
        <Field error={props.publicKeyError} hint={publicKeyHint} label="公開鍵">
          <Textarea
            mono={true}
            onChange={props.onPublicKeyChange}
            placeholder={publicKeyPlaceholder}
            ref={publicKeyRef}
            required={true}
            rows={4}
            value={props.publicKey}
          />
        </Field>
        <div className="ps-ssh-keys__file-picker-row">
          <label className="ps-ssh-keys__file-picker-button">
            <span>{filePickerLabel}</span>
            <input
              accept=".pub"
              aria-label="公開鍵ファイル"
              className="ps-ssh-keys__file-input"
              onChange={selectFile}
              type="file"
            />
          </label>
          <Text variant="muted">{filePickerDescription(props.fileName)}</Text>
        </div>
        <Button busy={props.registering} submit={true} variant="primary">
          {registerButtonLabel}
        </Button>
      </FormStack>
    </Card>
  );
};

export { KeyRegistrationForm };
