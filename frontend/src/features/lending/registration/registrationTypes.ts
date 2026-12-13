import type { Choice } from "../../../components/ui/ChoiceGroup/ChoiceGroup.tsx";
import type { FieldName } from "./registrationFields.ts";

interface FormControl {
  readonly value: string;
  readonly setValue: (value: string) => void;
  readonly error?: string | undefined;
}

interface FormFields {
  readonly fields: Readonly<Record<FieldName, FormControl>>;
  readonly preset: string;
  readonly presets: readonly Choice[];
  /** 選択したひな型の期限と上限は呼び出し側で各欄へ反映する。 */
  readonly onPresetChange: (value: string) => void;
}

interface LinkProps {
  readonly invitationUrl: string;
  readonly expiresAt: string;
  readonly onCopy: () => void;
}

type ViewState =
  | { readonly kind: "editing"; readonly onRegister: () => void }
  | { readonly kind: "complete"; readonly link: LinkProps }
  | {
      readonly kind: "lending-rejected";
      readonly link: LinkProps;
      readonly onRetry: () => void;
      /** どの欄にも結び付かない失敗の理由。欄のエラーは各欄に出す。 */
      readonly reason?: string | undefined;
    }
  | {
      readonly kind: "verify-lending";
      readonly link: LinkProps;
      readonly onFindLending: () => void;
    }
  | { readonly kind: "verify-user"; readonly onFindUser: () => void };

export type { FormControl, FormFields, LinkProps, ViewState };
