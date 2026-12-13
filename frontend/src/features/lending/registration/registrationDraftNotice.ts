export type RegistrationDraftNotice =
  | { readonly kind: "none" }
  | {
      readonly kind: "leaving";
      readonly onContinue: () => void;
      readonly onKeepAndLeave?: (() => void) | undefined;
      readonly onDiscardAndLeave: () => void;
    }
  | {
      readonly kind: "restored";
      readonly savedAt: Date;
      readonly now: Date;
      readonly onClear: () => void;
    };
