import type {
  InstanceConnection,
  InstanceEndpoint,
} from "../../../application/compute/instances.ts";
import type {
  ConsoleLending,
  NoConsoleLending,
} from "../../../application/lending/consoleReads.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";

type Lending = ConsoleLending | NoConsoleLending;

export interface ReadyInstanceDetailProps {
  readonly state: "ready";
  readonly ownerLabel: string | undefined;
  readonly instance: ComputeInstance;
  readonly lending: Lending;
  readonly connection: InstanceConnection | undefined;
  readonly connectionError: boolean;
  readonly endpoints: readonly InstanceEndpoint[];
  readonly now: Date;
  readonly actionError: string | undefined;
  readonly busy: boolean;
  readonly confirmingDelete: boolean;
  readonly stopped: boolean;
  readonly onRetryConnection: () => void;
  readonly onStart: () => void;
  readonly onStop: () => void;
  readonly onDelete: () => void;
  readonly onConfirmDelete: () => void;
  readonly onCancelDelete: () => void;
  readonly onToggleKeyLookup: (isEnabled: boolean) => void;
  readonly onUndoStop: () => void;
}

export type InstanceDetailState =
  | { readonly state: "no-owner"; readonly ownerLabel: string | undefined }
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly message: string;
      readonly onRetry: () => void;
    }
  | ReadyInstanceDetailProps;
