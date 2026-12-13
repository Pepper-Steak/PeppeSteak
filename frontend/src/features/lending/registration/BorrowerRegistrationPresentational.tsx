import type { ReactElement } from "react";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { BorrowerFieldsPresentational } from "./BorrowerFieldsPresentational.tsx";
import { RegistrationDraftNoticePresentational } from "./RegistrationDraftNoticePresentational.tsx";
import { RegistrationResultPresentational } from "./RegistrationResultPresentational.tsx";
import type { RegistrationDraftNotice } from "./registrationDraftNotice.ts";
import type { FormFields, ViewState } from "./registrationTypes.ts";

interface Props {
  readonly draft: RegistrationDraftNotice;
  readonly form: FormFields;
  readonly busy: boolean;
  readonly state: ViewState;
}

const BorrowerRegistrationPresentational = ({ draft, form, state, busy }: Props): ReactElement => (
  <Stack gap="large">
    <PageHeader title="借り手の登録" />
    <RegistrationDraftNoticePresentational draft={draft} />
    <BorrowerFieldsPresentational
      disabled={busy || (state.kind !== "editing" && state.kind !== "lending-rejected")}
      form={form}
      identityLocked={state.kind !== "editing"}
    />
    <RegistrationResultPresentational busy={busy} state={state} />
  </Stack>
);

export { BorrowerRegistrationPresentational };
