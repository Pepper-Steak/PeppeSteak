import type { ReactElement } from "react";
import type { Lending } from "../../../api/lending.ts";
import type { ComputeInstance } from "../../compute/public.ts";
import type { Operation } from "../../operation/public.ts";
import type { ExpiryStage } from "../expiryStage.ts";

export type DoneKind = "none" | "created" | "published" | "failed";
export type NextAction = "start" | "create" | "publish" | "retry";

export type BorrowerHomeProps =
  | { readonly state: "loading"; readonly ownerLabel: string | undefined }
  | {
      readonly state: "failed";
      readonly ownerLabel: string | undefined;
      readonly feedback: ReactElement;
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
