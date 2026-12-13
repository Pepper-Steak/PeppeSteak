import type { StatusPillProps } from "../../../components/ui/StatusPill/StatusPill.tsx";

type Resource = "cpu" | "memory" | "disk" | "vms" | "names";
interface Usage {
  readonly used: number;
  readonly limit: number;
}

interface Row {
  readonly id: string;
  readonly name: string;
  readonly status: StatusPillProps;
  readonly deadline: Date;
  readonly usage: Readonly<Record<Resource, Usage>>;
}
type List =
  | { readonly kind: "loading" | "empty" }
  | { readonly kind: "error"; readonly message: string; readonly onRetry: () => void }
  | {
      readonly kind: "ready";
      readonly rows: readonly Row[];
      readonly onOpen: (id: string) => void;
    };
interface BorrowerListProps {
  readonly list: List;
  readonly now: Date;
}
interface InstanceRow {
  readonly id: string;
  readonly name: string;
  readonly power: StatusPillProps;
  readonly canDelete: boolean;
}
interface InstancesProps {
  readonly rows: readonly InstanceRow[];
  readonly busy: boolean;
  readonly onDelete: (id: string) => void;
}

export type { BorrowerListProps, InstancesProps, List, Resource, Row };
