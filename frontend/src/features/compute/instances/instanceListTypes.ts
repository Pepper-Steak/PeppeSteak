import type { ReactElement } from "react";
import type { InstanceLifecycle, ObservedPowerState } from "../../../api/compute.ts";
import type { LendingStatus } from "../../lending/public.ts";

interface InstanceListItem {
  readonly id: string;
  readonly name: string;
  readonly lifecycle: InstanceLifecycle;
  readonly observedState: ObservedPowerState;
  readonly observedAt: string | null;
}

type InstanceListLending =
  | { readonly kind: "none" }
  | {
      readonly kind: "present";
      readonly limits: { readonly instanceCount: number };
      readonly usage: { readonly instanceCount: number };
      readonly status: LendingStatus;
    };

interface CommonProps {
  readonly ownerLabel: string | undefined;
}

type InstanceListProps =
  | (CommonProps & { readonly state: "loading" })
  | (CommonProps & {
      readonly state: "error";
      readonly feedback: ReactElement;
    })
  | (CommonProps & {
      readonly state: "ready";
      readonly instances: readonly InstanceListItem[];
      readonly lending: InstanceListLending;
      readonly now: Date;
      readonly onRetry: () => void;
    });

export type { InstanceListItem, InstanceListLending, InstanceListProps };
