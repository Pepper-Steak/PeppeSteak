// biome-ignore-all lint/security/noSecrets: Japanese application copy does not contain secrets.
import { type ReactElement, useState } from "react";
import { type BorrowerOwner, ownerKey } from "../../application/identity/ownerSelection.ts";
import type { ConsoleLendingStatus, Lending } from "../../application/lending/consoleReads.ts";
import { ApiErrorRedirect } from "../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../api/apiErrorRoute.ts";
import { ApiQueryError } from "../api/apiErrors.ts";
import { useApiUseCases } from "../app/apiUseCasesContext.ts";
import { useConsoleScope } from "../app/consoleScope.ts";
import { Notice } from "../ui/Notice/Notice.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../ui/Stack/Stack.tsx";
import { PublicationsFormContainer } from "./PublicationsFormContainer.tsx";
import {
  availableVmOptions,
  enabledNotice,
  publicationList,
  publicationPageError,
  refreshPublicationReads,
} from "./publicationPageState.ts";
import type { Props, PublicationField, PublicationFields } from "./publicationProps.ts";
import { inputFailure, viewLending, visibleProgress } from "./publicationViewState.ts";
import {
  type PublicationOperations,
  usePublicationOperations,
} from "./usePublicationOperations.ts";
import {
  endpointsKey,
  namesKey,
  type PublicationPageReads,
  usePublicationPageReads,
} from "./usePublicationPageReads.ts";

const emptyFields: PublicationFields = { instanceId: "", port: "", publicName: "" };
const publicationsPath = "/borrower/publications";

const fieldErrors = (operation: PublicationOperations): Props["errors"] => {
  if (operation.error !== undefined) {
    return inputFailure(operation.error);
  }
  return {};
};

const lendingStatus = (lending: Lending | undefined): ConsoleLendingStatus | undefined => {
  if (lending?.kind === "present") {
    return lending.status;
  }
  return undefined;
};

const screenProps = (
  reads: PublicationPageReads,
  operation: PublicationOperations,
): Pick<
  Props,
  | "busy"
  | "errors"
  | "heldNames"
  | "lending"
  | "list"
  | "notice"
  | "onRetry"
  | "progress"
  | "vmOptions"
> => ({
  busy: operation.isBusy,
  errors: fieldErrors(operation),
  heldNames: reads.names.data
    ?.filter(({ status }) => status === "held")
    .map(({ name }) => ({ name })),
  lending: viewLending(lendingStatus(reads.lending.data)),
  list: publicationList(reads, operation.remove),
  notice: enabledNotice(reads, operation),
  onRetry: async (): Promise<void> => refreshPublicationReads(reads),
  progress: visibleProgress(
    operation.operation,
    reads.endpoints.data?.find(({ id }) => id === operation.operation?.target.id),
  ),
  vmOptions: availableVmOptions(reads.instances.data ?? []),
});

const usePublicationsForm = (
  { lending, vmOptions, busy }: Pick<Props, "lending" | "vmOptions" | "busy">,
  register: PublicationOperations["register"],
): Pick<Props, "fields" | "onChange" | "onRegister"> => {
  const [fields, setFields] = useState<PublicationFields>(emptyFields);
  const onChange: Props["onChange"] = (field: PublicationField, value: string): void => {
    setFields((current) => ({ ...current, [field]: value }));
  };
  const onRegister = (): void => {
    if (
      busy ||
      lending !== "active" ||
      vmOptions.every(({ value }) => value !== fields.instanceId)
    ) {
      return;
    }
    register({
      instanceId: fields.instanceId,
      port: Number(fields.port),
      publicName: fields.publicName.trim(),
    });
  };
  return { fields, onChange, onRegister };
};

const OwnerPublications = ({
  owner,
  ownerLabel,
}: {
  readonly owner: BorrowerOwner;
  readonly ownerLabel: string | undefined;
}): ReactElement => {
  const { publicationActions } = useApiUseCases();
  const reads = usePublicationPageReads(owner);
  const operation = usePublicationOperations(owner, publicationActions, [
    endpointsKey(owner),
    namesKey(owner),
  ]);
  const screen = screenProps(reads, operation);
  const form = usePublicationsForm(screen, operation.register);
  const error = publicationPageError(reads);
  const failure = operation.error ?? (error instanceof ApiQueryError && error.failure);
  if (failure && apiErrorRoute(failure, publicationsPath) !== undefined) {
    return <ApiErrorRedirect failure={failure} />;
  }
  return <PublicationsFormContainer {...screen} {...form} ownerLabel={ownerLabel} />;
};

const PublicationsContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  if (owner === undefined) {
    return (
      <Stack>
        <PageHeader owner={ownerLabel} title="Web で公開" />
        <Notice title="持ち主を選択してください。" tone="note" />
      </Stack>
    );
  }
  return <OwnerPublications key={ownerKey(owner)} owner={owner} ownerLabel={ownerLabel} />;
};

export { PublicationsContainer };
