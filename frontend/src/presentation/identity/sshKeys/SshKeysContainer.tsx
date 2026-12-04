import { type ReactElement, useState } from "react";
import type { SshKey, SshPublicKeyFile } from "../../../application/identity/sshKeys.ts";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { ownerCaption } from "../../ownerCaption.ts";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { useMe } from "../useMe.ts";
import { SshKeysPresentational } from "./SshKeysPresentational.tsx";
import type { SshKeyDeletionState, SshKeyFormProps, SshKeyListState } from "./sshKeysTypes.ts";
import { failureMessage, useSshKeyRegistration } from "./useSshKeyRegistration.ts";
import { useDeleteSshKey, useSshKeys } from "./useSshKeys.ts";

type DeletionKind = "deleted" | "undone";

interface DeletionController {
  readonly state: SshKeyDeletionState;
  readonly onDelete: (key: SshKey, registeredKeyId: string | undefined) => void;
  readonly onConfirmDelete: () => void;
  readonly onCancelDelete: () => void;
  readonly onUndoRegistration: (keyId: string) => void;
  readonly onRetry: () => void;
  readonly clearSuccess: () => void;
}

interface DeleteIntent {
  readonly kind: DeletionKind;
  readonly registeredKeyId: string | undefined;
}

interface DeleteConfirmation extends DeleteIntent {
  readonly key: SshKey;
}

interface DeletionLocalState {
  readonly activeIntent: DeleteIntent;
  readonly confirmation: DeleteConfirmation | undefined;
  readonly success: DeletionKind | undefined;
}

const deletionState = (
  mutation: ReturnType<typeof useDeleteSshKey>,
  local: DeletionLocalState,
  retry: () => void,
): SshKeyDeletionState => {
  if (mutation.isPending && mutation.variables !== undefined) {
    return { keyId: mutation.variables, status: "pending" };
  }
  if (mutation.isError && mutation.variables !== undefined) {
    return {
      keyId: mutation.variables,
      message: failureMessage(mutation.error),
      onRetry: retry,
      status: "error",
    };
  }
  if (local.confirmation !== undefined) {
    return { key: local.confirmation.key, status: "confirming" };
  }
  if (local.success !== undefined) {
    return { kind: local.success, status: "success" };
  }
  return { status: "idle" };
};

const confirmPendingDelete = (
  confirmation: DeleteConfirmation | undefined,
  runDelete: (keyId: string, kind: DeletionKind, registeredKeyId: string | undefined) => void,
): void => {
  if (confirmation !== undefined) {
    runDelete(confirmation.key.id, confirmation.kind, confirmation.registeredKeyId);
  }
};

const useDeletion = (viewerId: string, resetRegistration: () => void): DeletionController => {
  const mutation = useDeleteSshKey(viewerId);
  const [local, setLocal] = useState<DeletionLocalState>({
    activeIntent: { kind: "deleted", registeredKeyId: undefined },
    confirmation: undefined,
    success: undefined,
  });
  const runDelete = (
    keyId: string,
    kind: DeletionKind,
    registeredKeyId: string | undefined,
  ): void => {
    if (mutation.isPending) {
      return;
    }
    setLocal((current) => ({
      ...current,
      activeIntent: { kind, registeredKeyId },
      confirmation: undefined,
      success: undefined,
    }));
    mutation.reset();
    mutation.mutate(keyId, {
      onSuccess: (): void => {
        if (kind === "undone" || keyId === registeredKeyId) {
          resetRegistration();
        }
        setLocal((current) => ({ ...current, success: kind }));
      },
    });
  };
  const onDelete = (key: SshKey, registeredKeyId: string | undefined): void => {
    if (mutation.isPending) {
      return;
    }
    setLocal((current) => ({
      ...current,
      confirmation: { key, kind: "deleted", registeredKeyId },
      success: undefined,
    }));
    mutation.reset();
  };
  const onConfirmDelete = (): void => confirmPendingDelete(local.confirmation, runDelete);
  const onCancelDelete = (): void =>
    setLocal((current) => ({ ...current, confirmation: undefined }));
  const retry = (): void => {
    if (mutation.variables !== undefined) {
      runDelete(mutation.variables, local.activeIntent.kind, local.activeIntent.registeredKeyId);
    }
  };
  const onUndoRegistration = (keyId: string): void => runDelete(keyId, "undone", keyId);
  const clearSuccess = (): void => setLocal((current) => ({ ...current, success: undefined }));
  return {
    onCancelDelete,
    onConfirmDelete,
    clearSuccess,
    onDelete,
    onRetry: retry,
    onUndoRegistration,
    state: deletionState(mutation, local, retry),
  };
};

const listState = (
  query: ReturnType<typeof useSshKeys>,
  activeDeletionId: string | undefined,
): SshKeyListState => {
  if (query.isError) {
    const retry = async (): Promise<void> => {
      await query.refetch();
    };
    return { message: failureMessage(query.error), onRetry: retry, status: "error" };
  }
  if (query.data === undefined) {
    return { status: "loading" };
  }
  if (query.data.length === 0) {
    return { status: "empty" };
  }
  return { deletingKeyId: activeDeletionId, keys: query.data, status: "ready" };
};

const deletingKeyId = (deletion: SshKeyDeletionState): string | undefined => {
  if (deletion.status === "pending") {
    return deletion.keyId;
  }
  return undefined;
};

interface PageFormActions {
  readonly onFileSelected: (file: SshPublicKeyFile) => Promise<void>;
  readonly onNameChange: (name: string) => void;
  readonly onPublicKeyChange: (publicKey: string) => void;
  readonly onRegister: () => void;
}

const formProps = (
  registration: ReturnType<typeof useSshKeyRegistration>,
  actions: PageFormActions,
): SshKeyFormProps => ({
  fileName: registration.fields.fileName,
  name: registration.fields.name,
  nameError: registration.nameError,
  ...actions,
  publicKey: registration.fields.publicKey,
  publicKeyError: registration.publicKeyError,
  registering: registration.registering,
});

interface PageActions {
  readonly onDelete: (key: SshKey) => void;
  readonly onConfirmDelete: () => void;
  readonly onCancelDelete: () => void;
  readonly onUndoRegistration: () => void;
  readonly form: SshKeyFormProps;
}

const usePageActions = (
  registration: ReturnType<typeof useSshKeyRegistration>,
  deletion: DeletionController,
): PageActions => {
  const onDelete = (key: SshKey): void => deletion.onDelete(key, registration.registered?.id);
  const onUndoRegistration = (): void => {
    if (registration.registered !== undefined) {
      deletion.onUndoRegistration(registration.registered.id);
    }
  };
  const onNameChange = (name: string): void => {
    deletion.clearSuccess();
    registration.onNameChange(name);
  };
  const onPublicKeyChange = (publicKey: string): void => {
    deletion.clearSuccess();
    registration.onPublicKeyChange(publicKey);
  };
  const onFileSelected = (file: SshPublicKeyFile): Promise<void> => {
    deletion.clearSuccess();
    return registration.onFileSelected(file);
  };
  const onRegister = (): void => {
    deletion.clearSuccess();
    registration.onRegister();
  };
  const actions: PageFormActions = { onFileSelected, onNameChange, onPublicKeyChange, onRegister };
  const form = formProps(registration, actions);
  return {
    form,
    onCancelDelete: deletion.onCancelDelete,
    onConfirmDelete: deletion.onConfirmDelete,
    onDelete,
    onUndoRegistration,
  };
};

const SshKeysForUser = ({
  ownerName,
  viewerId,
}: {
  readonly ownerName: string;
  readonly viewerId: string;
}): ReactElement => {
  const keys = useSshKeys(viewerId);
  const registration = useSshKeyRegistration(viewerId);
  const deletion = useDeletion(viewerId, registration.reset);
  const actions = usePageActions(registration, deletion);
  const list = listState(keys, deletingKeyId(deletion.state));
  return (
    <SshKeysPresentational
      deletion={deletion.state}
      form={actions.form}
      list={list}
      onCancelDelete={actions.onCancelDelete}
      onConfirmDelete={actions.onConfirmDelete}
      onDelete={actions.onDelete}
      onRetryDelete={deletion.onRetry}
      onUndoRegistration={actions.onUndoRegistration}
      ownerName={ownerName}
      registerError={registration.registerError}
      registered={registration.registered}
    />
  );
};

export const SshKeysContainer = (): ReactElement => {
  const me = useMe();
  if (me.data === undefined) {
    return (
      <ConsolePagePresentational title="接続の鍵" techName="SSH 公開鍵">
        <Notice title="利用者を確認中" tone="note" />
      </ConsolePagePresentational>
    );
  }
  return (
    <SshKeysForUser
      ownerName={ownerCaption({ kind: "user", displayName: me.data.displayName })}
      viewerId={me.data.id}
    />
  );
};

