import { type UseMutationResult, useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import type {
  BorrowerLending,
  GuardedTermsUpdate,
} from "../../../application/lending/lenderBorrowers.ts";
import {
  type LendingTermsErrors,
  type LendingTermsField,
  type LendingTermsInput,
  lendingTermsInput,
  toLendingTermsPatch,
} from "../../../application/lending/lendingTermsRules.ts";
import { ApiQueryError, unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { detailKey, listKey } from "./borrowersKeys.ts";
import { countdownMs, type Editor, failureText, undoFor, viewErrors } from "./borrowerTermsView.ts";

type Change = GuardedTermsUpdate & { readonly kind: "save" | "undo" };
interface UndoState {
  readonly until: number;
  readonly update: GuardedTermsUpdate;
}

const useChangeTerms = (id: string): UseMutationResult<BorrowerLending, Error, Change> => {
  const { lenderBorrowers } = useApiUseCases();
  const cache = useQueryClient();
  return useMutation({
    mutationFn: async (change: Change): Promise<BorrowerLending> =>
      unwrapApiResult(await lenderBorrowers.updateTerms(change)),
    onSuccess: (updated: BorrowerLending): void => {
      cache.setQueryData(detailKey(id), updated);
      cache.invalidateQueries({ exact: true, queryKey: listKey }).catch(() => undefined);
    },
  });
};

const makeUndo = (state: UndoState | undefined, send: (change: Change) => void): Editor["undo"] => {
  if (state === undefined) {
    return undefined;
  }
  const run = (): void => {
    if (Date.now() < state.until) {
      send({ ...state.update, kind: "undo" });
    }
  };
  return { run, until: state.until };
};

interface Draft {
  readonly base: BorrowerLending;
  readonly input: LendingTermsInput;
}
interface TermsInput {
  readonly base: BorrowerLending;
  readonly input: LendingTermsInput;
  readonly errors: LendingTermsErrors;
  readonly change: Editor["change"];
  readonly clear: () => void;
  readonly setErrors: (errors: LendingTermsErrors) => void;
}
const useTermsInput = (lending: BorrowerLending): TermsInput => {
  const [draft, setDraft] = useState<Draft | undefined>(undefined);
  const [errors, setErrors] = useState<LendingTermsErrors>({});
  const input = draft?.input ?? lendingTermsInput(lending);
  const base = draft?.base ?? lending;
  const change = (key: LendingTermsField, value: string): void => {
    setDraft({ base, input: { ...input, [key]: value } });
    if (errors[key] !== undefined) {
      const { [key]: _previous, ...next } = errors;
      setErrors(next);
    }
  };
  const clear = (): void => {
    setDraft(undefined);
    setErrors({});
  };
  return { base, change, clear, errors, input, setErrors };
};

const asFailure = (error: Error | null): Editor["failure"] => {
  if (error instanceof ApiQueryError) {
    return error.failure;
  }
  return undefined;
};

const messageFor = (failure: Editor["failure"]): Editor["message"] => {
  if (failure === undefined) {
    return undefined;
  }
  return failureText(failure);
};

const useBorrowerTermsEditor = (lending: BorrowerLending): Editor => {
  const cache = useQueryClient();
  const form = useTermsInput(lending);
  const changes = useChangeTerms(lending.id);
  const [undo, setUndo] = useState<UndoState>();
  const send = (change: Change): void => {
    setUndo(undefined);
    changes.mutate(change, {
      onSuccess: (updated: BorrowerLending): void => {
        form.clear();
        if (change.kind === "save") {
          setUndo({
            until: Date.now() + countdownMs,
            update: undoFor(change.before, updated, change.patch),
          });
        }
      },
    });
  };
  const save = (): void => {
    const result = toLendingTermsPatch(form.base, form.input, new Date());
    if (result.kind === "invalid") {
      form.setErrors(result.errors);
      return;
    }
    form.setErrors({});
    if (result.kind === "ready") {
      send({ before: form.base, kind: "save", patch: result.patch });
    }
  };
  const refresh = (): void => {
    form.clear();
    changes.reset();
    cache.invalidateQueries({ queryKey: detailKey(lending.id) }).catch(() => undefined);
  };
  const failure = asFailure(changes.error);
  return {
    busy: changes.isPending,
    change: form.change,
    didUndo: changes.isSuccess && changes.variables.kind === "undo",
    errors: viewErrors(form.errors),
    failure,
    input: form.input,
    message: messageFor(failure),
    refresh,
    save,
    undo: makeUndo(undo, send),
  };
};

export { useBorrowerTermsEditor };
