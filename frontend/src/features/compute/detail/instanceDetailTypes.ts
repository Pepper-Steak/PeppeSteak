import type { ReactElement } from "react";
import type { ComputeInstance, InstanceConnection } from "../../../api/compute.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { Lending } from "../../lending/public.ts";
import type { PublicationEndpoint } from "../../publication/public.ts";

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
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "error";
      readonly ownerLabel: string | undefined;
      readonly feedback: ReactElement;
    }
  | ReadyInstanceDetailProps;
