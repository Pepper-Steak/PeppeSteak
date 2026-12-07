import type { ComputeInstance } from "../../../application/compute/instances.ts";
import type { Lending } from "../../../application/lending/consoleReads.ts";
import type { ExpiryStage } from "../../../application/lending/expiry.ts";
import type { Operation } from "../../../application/operation/operation.ts";

export type DoneKind = "none" | "created" | "published" | "failed";
export type NextAction = "start" | "create" | "publish" | "retry";

export type BorrowerHomeProps =
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | { readonly state: "no-owner"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "failed";
      readonly ownerLabel: string | undefined;
      readonly onRetry: () => void;
      readonly message: string;
      readonly errors: readonly (Error | null | undefined)[];
    }
  | {
      readonly state: "ready";
      readonly ownerLabel: string | undefined;
      readonly lending: Lending;
      readonly instances: readonly ComputeInstance[];
      readonly operations: readonly Operation[];
      readonly expiry: ExpiryStage | undefined;
      readonly now: Date;
      readonly done: DoneKind;
      readonly next: NextAction;
    };

export type BorrowerHomeReadyProps = Extract<BorrowerHomeProps, { readonly state: "ready" }>;
