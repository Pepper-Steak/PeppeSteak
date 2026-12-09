import { useState } from "react";
import { type Blocker, useBlocker } from "react-router";
import type { OrganizationDraftStore } from "../../../application/identity/organizationDraft.ts";
import {
  type ApplicationDraft,
  type ApplicationErrors,
  type ApplicationField,
  hasDraftInput,
  toGoogleAccounts,
  validateApplication,
} from "../../../application/identity/organizationRules.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import type { ApplicationFormProps, DraftNotice } from "./organizationTypes.ts";
import { useApplyOrganization } from "./useOrganizationQueries.ts";

interface FormState {
  readonly values: ApplicationDraft;
  readonly restoredAt: Date | undefined;
  readonly showErrors: boolean;
}

const emptyDraft: ApplicationDraft = {
  domain: "",
  googleMode: "invited_only",
  name: "",
  purpose: "",
};

const problemMessages: Readonly<
  Record<ApplicationField, Readonly<Partial<Record<string, string>>>>
> = {
  domain: {
    invalidDomain: "ドメインの形を確認してください。例: lab.example.ac.jp",
    required: "Workspace のドメインを入力してください。",
  },
  name: {
    required: "組織の名前を入力してください。",
    tooLong: "組織の名前は 64 文字以内で入力してください。",
  },
  purpose: {
    required: "目的を入力してください。",
    tooLong: "目的は 500 文字以内で入力してください。",
  },
};

const visibleErrors = (state: FormState): Partial<Record<ApplicationField, string>> => {
  if (!state.showErrors) {
    return {};
  }
  return errorMessages(validateApplication(state.values));
};

const errorMessages = (errors: ApplicationErrors): Partial<Record<ApplicationField, string>> => {
  const messages: Partial<Record<ApplicationField, string>> = {};
  for (const field of ["name", "purpose", "domain"] as const) {
    const problem = errors[field];
    if (problem !== undefined) {
      messages[field] = problemMessages[field][problem] ?? problem;
    }
  }
  return messages;
};

const initialState = (store: OrganizationDraftStore, viewerId: string): FormState => {
  const saved = store.read(viewerId);
  if (saved === undefined) {
    return { restoredAt: undefined, showErrors: false, values: emptyDraft };
  }
  return { restoredAt: new Date(saved.savedAt), showErrors: false, values: saved.draft };
};

const saveDraft = (
  store: OrganizationDraftStore,
  viewerId: string,
  values: ApplicationDraft,
): void => {
  if (hasDraftInput(values)) {
    store.save(viewerId, { draft: values, savedAt: new Date().toISOString() });
    return;
  }
  store.clear(viewerId);
};

const draftNotice = (blocker: Blocker, state: FormState, discard: () => void): DraftNotice => {
  if (blocker.state === "blocked") {
    const leaveWithoutDraft = (): void => {
      discard();
      blocker.proceed();
    };
    return {
      draft: "leaving",
      onDiscard: leaveWithoutDraft,
      onLeave: blocker.proceed,
      onStay: blocker.reset,
    };
  }
  if (state.restoredAt !== undefined) {
    return { draft: "restored", onClear: discard, savedAt: state.restoredAt };
  }
  return { draft: "none" };
};

/** 組織の申請のフォーム。入力は下書きとして残し、入力の途中で画面を離れるときは知らせる。 */
const useApplicationForm = (viewerId: string, isEditable: boolean): ApplicationFormProps => {
  const { organizationDraft: store } = useApiUseCases();
  const [state, setState] = useState<FormState>(() => initialState(store, viewerId));
  const apply = useApplyOrganization();
  const blocker = useBlocker(isEditable && hasDraftInput(state.values) && !apply.isPending);
  const discard = (): void => {
    store.clear(viewerId);
    setState({ restoredAt: undefined, showErrors: false, values: emptyDraft });
  };
  const onChange = (values: ApplicationDraft): void => {
    saveDraft(store, viewerId, values);
    setState((current) => ({ ...current, values }));
  };
  const onSubmit = (): void => {
    const problems = validateApplication(state.values);
    setState((current) => ({ ...current, showErrors: true }));
    if (Object.keys(problems).length > 0) {
      return;
    }
    const { name, purpose, googleMode, domain } = state.values;
    apply.mutate(
      {
        googleAccounts: toGoogleAccounts(googleMode, domain),
        name: name.trim(),
        purpose: purpose.trim(),
      },
      { onSuccess: discard },
    );
  };
  return {
    draft: draftNotice(blocker, state, discard),
    errors: visibleErrors(state),
    onChange,
    onSubmit,
    submitError: apply.error?.message,
    submitting: apply.isPending,
    values: state.values,
  };
};

export { useApplicationForm };
