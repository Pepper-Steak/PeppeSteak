import type { SshKey, SshPublicKeyFile } from "../../../application/identity/sshKeys.ts";

export interface SshKeyFormProps {
  readonly name: string;
  readonly publicKey: string;
  readonly fileName: string | undefined;
  readonly nameError: string | undefined;
  readonly publicKeyError: string | undefined;
  readonly registering: boolean;
  readonly onNameChange: (name: string) => void;
  readonly onPublicKeyChange: (publicKey: string) => void;
  readonly onFileSelected: (file: SshPublicKeyFile) => Promise<void>;
  readonly onRegister: () => void;
}

export type SshKeyListState =
  | { readonly status: "loading" }
  | { readonly status: "empty" }
  | { readonly status: "error"; readonly message: string; readonly onRetry: () => void }
  | {
      readonly status: "ready";
      readonly keys: readonly SshKey[];
      readonly deletingKeyId: string | undefined;
    };

export type SshKeyDeletionState =
  | { readonly status: "idle" }
  | { readonly status: "confirming"; readonly key: SshKey }
  | { readonly status: "pending"; readonly keyId: string }
  | {
      readonly status: "error";
      readonly keyId: string;
      readonly message: string;
      readonly onRetry: () => void;
    }
  | { readonly status: "success"; readonly kind: "deleted" | "undone" };

export interface SshKeyRowProps {
  readonly keyData: SshKey;
  readonly deleting: boolean;
  readonly onDelete: (key: SshKey) => void;
}

export interface SshKeysPresentationalProps {
  /** 鍵の持ち主である個人の表示名。例: 個人（Alice） */
  readonly ownerName: string;
  readonly list: SshKeyListState;
  readonly deletion: SshKeyDeletionState;
  readonly form: SshKeyFormProps;
  readonly registerError: string | undefined;
  readonly registered: SshKey | undefined;
  readonly onDelete: (key: SshKey) => void;
  readonly onConfirmDelete: () => void;
  readonly onCancelDelete: () => void;
  readonly onUndoRegistration: () => void;
  readonly onRetryDelete: () => void;
}
