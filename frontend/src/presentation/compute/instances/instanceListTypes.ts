interface InstanceListItem {
  readonly id: string;
  readonly name: string;
  readonly lifecycle: "creating" | "awaiting_first_boot" | "ready" | "deleting";
  readonly observedState: "running" | "stopped" | "unknown";
  readonly observedAt: string | null;
}

type InstanceListLending =
  | { readonly kind: "none" }
  | {
      readonly kind: "present";
      readonly limits: { readonly instanceCount: number };
      readonly usage: { readonly instanceCount: number };
      readonly status: "active" | "paused" | "terminating" | "terminated";
    };

interface CommonProps {
  readonly ownerLabel: string | undefined;
}

type InstanceListProps =
  | (CommonProps & { readonly state: "no-owner" })
  | (CommonProps & { readonly state: "loading" })
  | (CommonProps & {
      readonly state: "error";
      readonly message: string;
      readonly errors: readonly (Error | null | undefined)[];
      readonly onRetry: () => void;
    })
  | (CommonProps & {
      readonly state: "ready";
      readonly instances: readonly InstanceListItem[];
      readonly lending: InstanceListLending;
      readonly now: Date;
      readonly onRetry: () => void;
    });

export type { InstanceListItem, InstanceListLending, InstanceListProps };
