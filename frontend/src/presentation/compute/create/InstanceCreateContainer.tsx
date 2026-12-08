import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { InstanceSize, InstanceTemplate } from "../../../application/compute/instances.ts";
import {
  type BorrowerOwner,
  requireOwnerId,
} from "../../../application/identity/ownerSelection.ts";
import type { Lending } from "../../../application/lending/consoleReads.ts";
import { instanceCreationAvailability } from "../../../application/lending/instanceCreation.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";
import { InstanceCreatePresentational } from "./InstanceCreatePresentational.tsx";
import type { CreateFormState } from "./useInstanceCreateForm.ts";
import { useCreateForm } from "./useInstanceCreateForm.ts";

const noOwnerLendingKey: QueryKey = ["lending", "no-owner"];
const templateCatalogKey: QueryKey = ["compute", "catalog", "templates"];
const sizeCatalogKey: QueryKey = ["compute", "catalog", "sizes"];
const lendingQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerLendingKey;
  }
  return ownerQueryKey("lending", owner, "home");
};

interface CreationReads {
  readonly lending: UseQueryResult<Lending, Error>;
  readonly templates: UseQueryResult<readonly InstanceTemplate[], Error>;
  readonly sizes: UseQueryResult<readonly InstanceSize[], Error>;
}

const useCreationReads = (owner: BorrowerOwner | undefined): CreationReads => {
  const { compute, consoleReads } = useApiUseCases();
  const lending = useQuery<Lending>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<Lending> =>
      unwrapApiResult(await consoleReads.getLending(requireOwnerId(owner))),
    queryKey: lendingQueryKey(owner),
  });
  const templates = useQuery<readonly InstanceTemplate[]>({
    queryFn: async (): Promise<readonly InstanceTemplate[]> =>
      unwrapApiResult(await compute.listTemplates()),
    queryKey: templateCatalogKey,
  });
  const sizes = useQuery<readonly InstanceSize[]>({
    queryFn: async (): Promise<readonly InstanceSize[]> =>
      unwrapApiResult(await compute.listSizes()),
    queryKey: sizeCatalogKey,
  });
  return { lending, sizes, templates };
};

const retryReads = async (reads: CreationReads): Promise<void> => {
  await Promise.all([reads.lending.refetch(), reads.templates.refetch(), reads.sizes.refetch()]);
};

const hasReadError = (reads: CreationReads): boolean =>
  reads.lending.isError || reads.templates.isError || reads.sizes.isError;

interface CreationData {
  readonly lending: Lending;
  readonly templates: readonly InstanceTemplate[];
  readonly sizes: readonly InstanceSize[];
}

const getCreationData = (reads: CreationReads): CreationData | undefined => {
  if (
    reads.lending.data === undefined ||
    reads.templates.data === undefined ||
    reads.sizes.data === undefined
  ) {
    return undefined;
  }
  return {
    lending: reads.lending.data,
    sizes: reads.sizes.data,
    templates: reads.templates.data,
  };
};

const renderCreatePage = (
  owner: BorrowerOwner | undefined,
  ownerLabel: string | undefined,
  reads: CreationReads,
  form: CreateFormState,
): ReactElement => {
  if (owner === undefined) {
    return <InstanceCreatePresentational ownerLabel={ownerLabel} state="no-owner" />;
  }
  if (hasReadError(reads)) {
    const onRetry = async (): Promise<void> => retryReads(reads);
    return (
      <InstanceCreatePresentational
        errors={[reads.lending.error, reads.templates.error, reads.sizes.error]}
        message="VM の作成情報を取得できませんでした。"
        onRetry={onRetry}
        ownerLabel={ownerLabel}
        state="error"
      />
    );
  }
  const data = getCreationData(reads);
  if (data === undefined) {
    return <InstanceCreatePresentational ownerLabel={ownerLabel} state="loading" />;
  }
  return (
    <InstanceCreatePresentational
      {...form}
      availability={instanceCreationAvailability(
        data.lending,
        data.sizes.find((size: InstanceSize) => size.id === form.sizeId),
      )}
      lending={data.lending}
      ownerLabel={ownerLabel}
      sizes={data.sizes}
      state="ready"
      templates={data.templates}
    />
  );
};

export const InstanceCreateContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  const { clipboard, compute } = useApiUseCases();
  const reads = useCreationReads(owner);
  const form = useCreateForm({
    clipboard,
    compute,
    owner,
    sizes: reads.sizes.data,
    templates: reads.templates.data,
  });
  return renderCreatePage(owner, ownerLabel, reads, form);
};
