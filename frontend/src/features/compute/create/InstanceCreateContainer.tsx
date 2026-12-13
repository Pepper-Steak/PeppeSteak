import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { sizeCatalogOptions, templateCatalogOptions } from "../../../api/compute.ts";
import { lendingOptions } from "../../../api/lending.ts";
import { browserCopyText as clipboard } from "../../../lib/browserCopyText.ts";
import { ApiReadFeedback } from "../../../shell/errors/ApiReadFeedback.tsx";
import { useOwnedConsoleScope } from "../../../shell/layouts/consoleScope.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { Lending } from "../../lending/public.ts";
import { instanceCreationAvailability } from "../../lending/public.ts";
import type { InstanceSize, InstanceTemplate } from "../instances.ts";
import { compute } from "../instances.ts";
import { InstanceCreatePresentational } from "./InstanceCreatePresentational.tsx";
import type { CreateFormState } from "./useInstanceCreateForm.ts";
import { useCreateForm } from "./useInstanceCreateForm.ts";

interface CreationReads {
  readonly lending: UseQueryResult<Lending, Error>;
  readonly templates: UseQueryResult<readonly InstanceTemplate[], Error>;
  readonly sizes: UseQueryResult<readonly InstanceSize[], Error>;
}

const useCreationReads = (owner: BorrowerOwner): CreationReads => {
  const lending = useQuery<Lending>({
    ...lendingOptions(owner),
  });
  const templates = useQuery<readonly InstanceTemplate[]>(templateCatalogOptions());
  const sizes = useQuery<readonly InstanceSize[]>(sizeCatalogOptions());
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
  ownerLabel: string | undefined,
  reads: CreationReads,
  form: CreateFormState,
): ReactElement => {
  if (hasReadError(reads)) {
    const onRetry = async (): Promise<void> => retryReads(reads);
    return (
      <InstanceCreatePresentational
        feedback={
          <ApiReadFeedback
            errors={[reads.lending.error, reads.templates.error, reads.sizes.error]}
            title="VM の作成情報を取得できませんでした。"
            onRetry={onRetry}
          />
        }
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
  const { owner, ownerLabel } = useOwnedConsoleScope();
  const reads = useCreationReads(owner);
  const form = useCreateForm({
    clipboard,
    compute,
    owner,
    sizes: reads.sizes.data,
    templates: reads.templates.data,
  });
  return renderCreatePage(ownerLabel, reads, form);
};
