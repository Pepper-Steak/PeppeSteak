import { useState } from "react";
import type {
  SshKey,
  SshKeyFileReaderPort,
  SshPublicKeyFile,
} from "../../../application/identity/sshKeys.ts";
import { ApiQueryError, apiFailureMessage, fieldErrorMessages } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useRegisterSshKey } from "./useSshKeys.ts";

const publicKeyFileName = /\.pub$/iu;
const fileNameError = ".pub ファイルを選んでください。";
const fileReadError = "ファイルを読み込めませんでした。公開鍵をコピーして貼り付けてください。";
const genericFailure = "通信できませんでした。もう一度お試しください。";

const failureMessage = (error: Error): string => {
  if (error instanceof ApiQueryError) {
    return apiFailureMessage(error.failure);
  }
  return genericFailure;
};

const sshKeyFieldError = (error: Error | null, field: string): string | undefined => {
  if (!(error instanceof ApiQueryError)) {
    return undefined;
  }
  const messages = fieldErrorMessages(error.failure, field);
  if (messages.length === 0) {
    return undefined;
  }
  return messages.join(" ");
};

interface RegistrationFields {
  readonly name: string;
  readonly publicKey: string;
  readonly fileName: string | undefined;
  readonly fileError: string | undefined;
}

interface RegistrationFieldActions {
  readonly fields: RegistrationFields;
  readonly onNameChange: (name: string) => void;
  readonly onPublicKeyChange: (publicKey: string) => void;
  readonly onFileSelected: (file: SshPublicKeyFile) => Promise<void>;
  readonly clear: () => void;
  readonly clearFileError: () => void;
}

interface RegistrationController extends RegistrationFieldActions {
  readonly nameError: string | undefined;
  readonly publicKeyError: string | undefined;
  readonly registerError: string | undefined;
  readonly registered: SshKey | undefined;
  readonly registering: boolean;
  readonly onRegister: () => void;
  readonly reset: () => void;
}

const emptyFields: RegistrationFields = {
  fileError: undefined,
  fileName: undefined,
  name: "",
  publicKey: "",
};

const useRegistrationFields = (
  fileReader: SshKeyFileReaderPort,
  clearMutation: () => void,
): RegistrationFieldActions => {
  const [fields, setFields] = useState<RegistrationFields>(emptyFields);
  const onNameChange = (name: string): void => {
    setFields((current) => ({ ...current, name }));
    clearMutation();
  };
  const onPublicKeyChange = (publicKey: string): void => {
    setFields((current) => ({ ...current, fileError: undefined, fileName: undefined, publicKey }));
    clearMutation();
  };
  const onFileSelected = async (file: SshPublicKeyFile): Promise<void> => {
    clearMutation();
    if (!publicKeyFileName.test(file.name)) {
      setFields((current) => ({ ...current, fileError: fileNameError, fileName: undefined }));
      return;
    }
    try {
      const publicKey = await fileReader.read(file);
      setFields((current) => ({
        ...current,
        fileError: undefined,
        fileName: file.name,
        publicKey,
      }));
    } catch {
      setFields((current) => ({ ...current, fileError: fileReadError, fileName: undefined }));
    }
  };
  const clear = (): void => setFields(emptyFields);
  const clearFileError = (): void => setFields((current) => ({ ...current, fileError: undefined }));
  return { clear, clearFileError, fields, onFileSelected, onNameChange, onPublicKeyChange };
};

type RegisterMutation = ReturnType<typeof useRegisterSshKey>;

interface RegistrationStatus {
  readonly nameError: string | undefined;
  readonly publicKeyError: string | undefined;
  readonly registerError: string | undefined;
  readonly registered: SshKey | undefined;
}

const registrationStatus = (
  mutation: RegisterMutation,
  fields: RegistrationFields,
): RegistrationStatus => {
  const nameError = sshKeyFieldError(mutation.error, "name");
  const serverPublicKeyError = sshKeyFieldError(mutation.error, "publicKey");
  const publicKeyError = serverPublicKeyError ?? fields.fileError;
  let registerError: string | undefined;
  if (mutation.isError && nameError === undefined && serverPublicKeyError === undefined) {
    registerError = failureMessage(mutation.error);
  }
  let registered: SshKey | undefined;
  if (mutation.isSuccess) {
    registered = mutation.data;
  }
  return { nameError, publicKeyError, registered, registerError };
};

const registrationHandler = (
  mutation: RegisterMutation,
  fields: RegistrationFieldActions,
): (() => void) => {
  const onRegister = (): void => {
    if (mutation.isPending) {
      return;
    }
    fields.clearFileError();
    mutation.reset();
    mutation.mutate(
      { name: fields.fields.name, publicKey: fields.fields.publicKey },
      {
        onSuccess: (): void => {
          fields.clear();
        },
      },
    );
  };
  return onRegister;
};

const useSshKeyRegistration = (viewerId: string): RegistrationController => {
  const { sshKeyFileReader } = useApiUseCases();
  const mutation = useRegisterSshKey(viewerId);
  const reset = (): void => mutation.reset();
  const fields = useRegistrationFields(sshKeyFileReader, reset);
  const onRegister = registrationHandler(mutation, fields);
  const status = registrationStatus(mutation, fields.fields);
  return {
    ...fields,
    ...status,
    onRegister,
    registering: mutation.isPending,
    reset,
  };
};

export { failureMessage, useSshKeyRegistration };
