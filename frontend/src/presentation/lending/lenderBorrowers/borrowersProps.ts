interface Row {
  readonly id: string;
  readonly name: string;
  readonly status: string;
  readonly deadline: string;
  readonly usage: string;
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
}
interface InstanceRow {
  readonly id: string;
  readonly name: string;
  readonly power: string;
  readonly canDelete: boolean;
}
interface InstancesProps {
  readonly rows: readonly InstanceRow[];
  readonly busy: boolean;
  readonly onDelete: (id: string) => void;
}

export type { BorrowerListProps, InstancesProps, List, Row };
