import type { ConfirmFact } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import type { Step } from "../../../components/ui/Stepper/Stepper.tsx";

interface Confirmation {
  readonly kind: "confirm";
  readonly name: string;
  readonly facts: readonly ConfirmFact[];
  readonly busy: boolean;
  readonly error: string | undefined;
  readonly onConfirm: () => void;
}

interface Unavailable {
  readonly kind: "unavailable";
  readonly message: string;
}

interface Progress {
  readonly kind: "running";
  readonly steps: readonly Step[];
  readonly message: string;
  readonly detail: string | undefined;
  readonly tone: "note" | "success" | "error";
  readonly onContinue: (() => void) | undefined;
}

interface LendingEndProps {
  readonly view: Confirmation | Progress | Unavailable;
  readonly onBack: () => void;
}

export type { LendingEndProps, Progress };
