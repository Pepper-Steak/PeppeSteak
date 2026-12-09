import type {
  ComputeInstance,
  InstanceConnection,
} from "../../../application/compute/instances.ts";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { Lending } from "../../../application/lending/consoleReads.ts";
import type { PublicationEndpoint } from "../../../application/publication/endpoints.ts";

export const isInstanceForOwner = (
  instance: Pick<ComputeInstance, "borrowerId">,
  owner: Pick<BorrowerOwner, "id">,
): boolean => instance.borrowerId === owner.id;

export interface ReadyInstanceDetailProps {
  readonly state: "ready";
  readonly ownerLabel: string | undefined;
  readonly instance: ComputeInstance;
  readonly lending: Lending;
  readonly connection: InstanceConnection | undefined;
  readonly connectionError: boolean;
  readonly endpoints: readonly PublicationEndpoint[];
  readonly now: Date;
  readonly actionError: string | undefined;
  readonly busy: boolean;
  readonly keyLookupBusy: boolean;
  readonly confirmingDelete: boolean;
  readonly stopped: boolean;
  readonly onRetryConnection: () => void;
  readonly onStart: () => Promise<void>;
  readonly onStop: () => Promise<void>;
  readonly onDelete: () => void;
  readonly onConfirmDelete: () => Promise<void>;
  readonly onCancelDelete: () => void;
  readonly onToggleKeyLookup: (isEnabled: boolean) => Promise<void>;
  readonly onUndoStop: () => Promise<void>;
}

export type InstanceDetailState =
  | { readonly state: "no-owner"; readonly ownerLabel: string | undefined }
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly errors: readonly (Error | null | undefined)[];
      readonly onRetry: () => void;
    }
  | ReadyInstanceDetailProps;
