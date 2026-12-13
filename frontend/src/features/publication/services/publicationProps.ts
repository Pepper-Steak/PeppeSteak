import type { SelectOption } from "../../../components/ui/Field/Select.tsx";
import type { Step } from "../../../components/ui/Stepper/Stepper.tsx";

interface PublicationRow {
  readonly id: string;
  readonly name: string;
  readonly target: string;
  readonly status: "failed" | "pending" | "ready";
  readonly onRemove: () => void;
  readonly url?: string | undefined;
  readonly onCopyUrl?: (() => void) | undefined;
}

type PublicationList =
  | { readonly status: "loading" | "empty" }
  | { readonly status: "error"; readonly message: string }
  | { readonly status: "ready"; readonly rows: readonly PublicationRow[] };

interface PublicationFields {
  readonly publicName: string;
  readonly instanceId: string;
  readonly port: string;
}
type PublicationField = keyof PublicationFields;
type PublicationFieldErrors = Partial<Record<PublicationField, string | undefined>>;

interface PublicationNotice {
  readonly kind: "error" | "success" | "note";
  readonly title: string;
  readonly onUndo?: (() => void) | undefined;
}

interface HeldName {
  readonly name: string;
  readonly releasedOn?: string | undefined;
}

interface Props {
  readonly publicSuffix?: string | undefined;
  readonly ownerLabel: string | undefined;
  readonly list: PublicationList;
  readonly heldNames: readonly HeldName[] | undefined;
  readonly onPublicNameBlur?: (() => void) | undefined;
  readonly onRetry: () => void;
  readonly lending: "active" | "paused" | "unavailable";
  readonly fields: PublicationFields;
  readonly errors: PublicationFieldErrors;
  readonly onChange: (field: PublicationField, value: string) => void;
  readonly vmOptions: readonly SelectOption[];
  readonly onRegister: () => void;
  readonly busy: boolean;
  readonly progress: readonly Step[] | undefined;
  readonly copyNotice?: PublicationNotice | undefined;
  readonly notice: PublicationNotice | undefined;
}

export type {
  HeldName,
  Props,
  PublicationField,
  PublicationFieldErrors,
  PublicationFields,
  PublicationList,
  PublicationNotice,
  PublicationRow,
};
