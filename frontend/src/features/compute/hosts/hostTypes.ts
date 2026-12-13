import type {
  AdminTemplate,
  ComputeHost,
  HostResources,
  TemplateSource,
} from "../../../api/compute.ts";
import type { ListContent } from "../../../components/ui/ListState/ListState.tsx";

export type HostRow = ComputeHost;
export type TemplateRow = AdminTemplate;
export type Capacity = HostResources;
export type Source = TemplateSource;

export type Listing<T> = ListContent<{ readonly items: readonly T[] }>;

export type Update =
  | { readonly kind: "capacity"; readonly id: string; readonly value: Capacity }
  | { readonly kind: "maintenance"; readonly id: string; readonly value: boolean }
  | { readonly kind: "registration"; readonly name: string; readonly sources: readonly Source[] }
  | { readonly kind: "enablement"; readonly id: string; readonly value: boolean };

export interface DisableConfirmation {
  readonly id: string;
  readonly onCancel: () => void;
  readonly onConfirm: () => void;
}
