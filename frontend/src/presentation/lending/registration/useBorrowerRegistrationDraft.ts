import { useState } from "react";
import { type Blocker, useBlocker } from "react-router";
import {
  type BorrowerLoanDraft,
  type BorrowerRegistrationDraftStore,
  borrowerLoanDraftTerms,
} from "../../../application/lending/borrowerRegistrationDraft.ts";
import type { RegistrationDraftNotice } from "./registrationDraftNotice.ts";

type RegistrationInput = BorrowerLoanDraft & { readonly displayName: string };

interface DraftState {
  readonly values: RegistrationInput;
  readonly restoredAt?: string | undefined;
  readonly isSaved: boolean;
  readonly viewerId: string;
}

interface RegistrationDraft {
  readonly values: RegistrationInput;
  readonly notice: RegistrationDraftNotice;
  readonly change: (values: RegistrationInput) => void;
  readonly clear: () => void;
}

const emptyInput: RegistrationInput = {
  cpuCores: "",
  displayName: "",
  expiresAt: "",
  instanceCount: "",
  memoryMiB: "",
  publicNameCount: "",
  storageGiB: "",
};

const hasInput = (draft: BorrowerLoanDraft): boolean =>
  Object.values(draft).some((value) => value.trim() !== "");

const initialState = (store: BorrowerRegistrationDraftStore, viewerId: string): DraftState => {
  const saved = store.read(viewerId);
  if (saved === undefined) {
    return { isSaved: false, values: emptyInput, viewerId };
  }
  return {
    restoredAt: saved.savedAt,
    isSaved: true,
    values: { ...saved.terms, displayName: "" },
    viewerId,
  };
};

const forViewer = (
  current: DraftState,
  store: BorrowerRegistrationDraftStore,
  viewerId: string,
): DraftState => {
  if (current.viewerId === viewerId) {
    return current;
  }
  return initialState(store, viewerId);
};

const draftTime = new Intl.DateTimeFormat("ja-JP", {
  dateStyle: "short",
  timeStyle: "short",
});

const keepAction = (isSaved: boolean, proceed: () => void): (() => void) | undefined => {
  if (isSaved) {
    return proceed;
  }
  return undefined;
};

const noticeFor = (
  blocker: Blocker,
  state: DraftState,
  clear: () => void,
): RegistrationDraftNotice => {
  if (blocker.state === "blocked") {
    const onDiscardAndLeave = (): void => {
      clear();
      blocker.proceed();
    };
    return {
      kind: "leaving",
      onContinue: blocker.reset,
      onDiscardAndLeave,
      onKeepAndLeave: keepAction(state.isSaved, blocker.proceed),
    };
  }
  if (state.restoredAt !== undefined) {
    return {
      kind: "restored",
      onClear: clear,
      restoredAt: draftTime.format(Date.parse(state.restoredAt)),
    };
  }
  return { kind: "none" };
};

/** 貸出作成の送信中・結果確認中には、呼び出し元で移動確認を無効にする。 */
export const useBorrowerRegistrationDraft = (
  store: BorrowerRegistrationDraftStore,
  viewerId: string,
  shouldConfirmLeave: boolean,
): RegistrationDraft => {
  const [current, setState] = useState<DraftState>(() => initialState(store, viewerId));
  const state = forViewer(current, store, viewerId);
  if (state !== current) {
    setState(state);
  }
  const blocker = useBlocker(shouldConfirmLeave && hasInput(state.values));
  const clear = (): void => {
    store.clear(viewerId);
    setState({ isSaved: false, values: emptyInput, viewerId });
  };
  const change = (values: RegistrationInput): void => {
    const terms = borrowerLoanDraftTerms(values);
    if (hasInput(terms)) {
      const isSaved = store.save(viewerId, { savedAt: new Date().toISOString(), terms });
      setState({ ...state, isSaved, values });
      return;
    }
    store.clear(viewerId);
    setState({ isSaved: false, values, viewerId });
  };
  return { change, clear, notice: noticeFor(blocker, state, clear), values: state.values };
};
