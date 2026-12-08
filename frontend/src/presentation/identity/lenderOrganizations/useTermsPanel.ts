import type { UseMutationResult } from "@tanstack/react-query";
import { useState } from "react";
import type { ApprovalOutcome } from "../../../application/identity/lenderOrganizations.ts";
import type { GoogleAccountMode } from "../../../application/identity/organizationRules.ts";
import type { Organization } from "../../../application/identity/organizations.ts";
import {
  type LendingLimits,
  type LendingTermsInput,
  toLendingTerms,
} from "../../../application/lending/lendingTermsRules.ts";
import type {
  GoogleSettings,
  LendingTermsFormProps,
  OutcomeNotice,
  RejectionState,
  TermsPanel,
} from "./lenderOrganizationTypes.ts";
import {
  approval,
  approvalError,
  defaultTerms,
  domainError,
  type GoogleInput,
  googleFromApplication,
  outcomeNotice,
  termsErrorMessages,
  termsErrors,
} from "./termsForm.ts";
import {
  useApproveAndLend,
  useAttachLending,
  useRejectOrganization,
} from "./useLenderOrganizationQueries.ts";

interface FormState {
  readonly terms: LendingTermsInput;
  readonly google: GoogleInput;
  readonly showErrors: boolean;
  readonly confirmingReject: boolean;
}

interface Selection {
  readonly kind: "approve" | "lend";
  readonly organization: Organization;
  readonly form: FormState;
}

interface Mutations {
  readonly approve: ReturnType<typeof useApproveAndLend>;
  readonly lend: ReturnType<typeof useAttachLending>;
  readonly reject: ReturnType<typeof useRejectOrganization>;
}

interface PanelContext {
  readonly selection: Selection;
  readonly mutations: Mutations;
  readonly now: Date;
  readonly update: (change: Partial<FormState>) => void;
  readonly notify: (outcome: OutcomeNotice) => void;
  readonly close: () => void;
}

interface TermsPanelController {
  readonly panel: TermsPanel | undefined;
  readonly open: (kind: "approve" | "lend", organization: Organization) => void;
  readonly close: () => void;
}

const freshForm = (organization: Organization): FormState => ({
  confirmingReject: false,
  google: googleFromApplication(organization),
  showErrors: false,
  terms: defaultTerms,
});

const firstMessage = (...messages: readonly (string | undefined)[]): string | undefined =>
  messages.find((message) => message !== undefined);

const errorOf = (
  mutation: UseMutationResult<unknown, Error, never> | { readonly error: Error | null },
): string | undefined => mutation.error?.message;

const termsProps = ({ selection, now, update }: PanelContext): LendingTermsFormProps => {
  let errors: LendingTermsFormProps["errors"] = {};
  if (selection.form.showErrors) {
    errors = termsErrorMessages(termsErrors(toLendingTerms(selection.form.terms, now)));
  }
  const onChange = (terms: LendingTermsInput): void => update({ terms });
  return { errors, onChange, terms: selection.form.terms };
};

const googleSettings = ({ selection, update }: PanelContext): GoogleSettings => {
  const { google, showErrors } = selection.form;
  let shownError: string | undefined;
  if (showErrors) {
    shownError = domainError(google);
  }
  return {
    canCreate: google.canCreate,
    domain: google.domain,
    domainError: shownError,
    mode: google.mode,
    onCanCreateChange: (canCreate: boolean): void => update({ google: { ...google, canCreate } }),
    onDomainChange: (domain: string): void => update({ google: { ...google, domain } }),
    onModeChange: (mode: GoogleAccountMode): void => update({ google: { ...google, mode } }),
  };
};

const rejectionState = (context: PanelContext): RejectionState => {
  const { selection, mutations, update, notify, close } = context;
  const { organization } = selection;
  const onConfirm = (): void => {
    mutations.reject.mutate(organization.id, {
      onSuccess: (): void => {
        notify({ kind: "rejected", name: organization.name });
        close();
      },
    });
  };
  return {
    busy: mutations.reject.isPending,
    confirming: selection.form.confirmingReject,
    onCancel: (): void => update({ confirmingReject: false }),
    onConfirm,
    onReject: (): void => update({ confirmingReject: true }),
  };
};

/** 入力に問題がなければ、送る上限と期限を返す。 */
const readyTerms = ({
  selection,
  now,
}: PanelContext): { readonly expiresAt: string; readonly limits: LendingLimits } | undefined => {
  const result = toLendingTerms(selection.form.terms, now);
  if (!result.valid) {
    return undefined;
  }
  if (selection.kind === "approve" && domainError(selection.form.google) !== undefined) {
    return undefined;
  }
  return { expiresAt: result.expiresAt, limits: result.limits };
};

const submitHandler = (context: PanelContext): (() => void) => {
  const { selection, mutations, update, notify, close } = context;
  const finish = (outcome: ApprovalOutcome): void => {
    if (outcome.kind !== "approvalFailed") {
      notify(outcomeNotice(outcome, selection.organization.name, selection.kind));
      close();
    }
  };
  return (): void => {
    update({ showErrors: true });
    const terms = readyTerms(context);
    if (terms === undefined) {
      return;
    }
    const organizationId = selection.organization.id;
    if (selection.kind === "lend") {
      mutations.lend.mutate({ organizationId, terms }, { onSuccess: finish });
      return;
    }
    const input = { approval: approval(selection.form.google), organizationId, terms };
    mutations.approve.mutate(input, { onSuccess: finish });
  };
};

const toPanel = (context: PanelContext): TermsPanel => {
  const { selection, mutations, close } = context;
  const common = {
    onClose: close,
    onSubmit: submitHandler(context),
    organization: selection.organization,
    terms: termsProps(context),
  };
  if (selection.kind === "lend") {
    const error = firstMessage(approvalError(mutations.lend.data), errorOf(mutations.lend));
    return { ...common, error, kind: "lend", submitting: mutations.lend.isPending };
  }
  return {
    ...common,
    error: firstMessage(
      approvalError(mutations.approve.data),
      errorOf(mutations.approve),
      errorOf(mutations.reject),
    ),
    google: googleSettings(context),
    kind: "approve",
    rejection: rejectionState(context),
    submitting: mutations.approve.isPending,
  };
};

/** 承認と貸出の作成、または貸出の付け直しのパネル。結果は outcome で画面の上に知らせる。 */
const useTermsPanel = (
  now: Date,
  notify: (outcome: OutcomeNotice) => void,
): TermsPanelController => {
  const [selection, setSelection] = useState<Selection | undefined>(undefined);
  const mutations: Mutations = {
    approve: useApproveAndLend(),
    lend: useAttachLending(),
    reject: useRejectOrganization(),
  };
  const close = (): void => setSelection(undefined);
  const open = (kind: "approve" | "lend", organization: Organization): void => {
    for (const mutation of Object.values(mutations)) {
      mutation.reset();
    }
    notify({ kind: "none" });
    setSelection({ form: freshForm(organization), kind, organization });
  };
  if (selection === undefined) {
    return { close, open, panel: undefined };
  }
  const update = (change: Partial<FormState>): void =>
    setSelection({ ...selection, form: { ...selection.form, ...change } });
  return { close, open, panel: toPanel({ close, mutations, notify, now, selection, update }) };
};

export { useTermsPanel };
