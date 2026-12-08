import { type ReactElement, useState } from "react";
import { Navigate, useParams } from "react-router";
import type { ComputeInstance } from "../../../application/compute/instances.ts";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { Lending } from "../../../application/lending/consoleReads.ts";
import type { PublicationEndpoint } from "../../../application/publication/endpoints.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { InstanceDetailPresentational } from "./InstanceDetailPresentational.tsx";
import type { InstanceDetailState } from "./instanceDetailTypes.ts";
import { isInstanceForOwner } from "./instanceDetailTypes.ts";
import type { InstanceDetailActions } from "./useInstanceDetailActions.ts";
import { useInstanceDetailActions } from "./useInstanceDetailActions.ts";
import { type InstanceDetailReads, useInstanceDetailReads } from "./useInstanceDetailReads.ts";

interface DetailData {
  readonly instance: ComputeInstance;
  readonly lending: Lending;
  readonly endpoints: readonly PublicationEndpoint[];
}

interface RenderDetailOptions {
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
  readonly instanceId: string;
  readonly reads: InstanceDetailReads;
  readonly actions: InstanceDetailActions;
  readonly now: Date;
}

const detailData = (reads: InstanceDetailReads): DetailData | undefined => {
  if (
    reads.instance.data === undefined ||
    reads.lending.data === undefined ||
    reads.endpoints.data === undefined
  ) {
    return undefined;
  }
  return {
    endpoints: reads.endpoints.data,
    instance: reads.instance.data,
    lending: reads.lending.data,
  };
};

const hasReadError = (reads: InstanceDetailReads): boolean =>
  reads.instance.isError || reads.lending.isError || reads.endpoints.isError;

const retryReads = async (reads: InstanceDetailReads): Promise<void> => {
  await Promise.all([
    reads.instance.refetch(),
    reads.connection.refetch(),
    reads.endpoints.refetch(),
    reads.lending.refetch(),
  ]);
};

const detailState = ({
  owner,
  ownerLabel,
  instanceId,
  reads,
  actions,
  now,
}: RenderDetailOptions): InstanceDetailState => {
  if (owner === undefined) {
    return { ownerLabel, state: "no-owner" };
  }
  if (hasReadError(reads)) {
    const onRetry = async (): Promise<void> => retryReads(reads);
    return {
      errors: [reads.instance.error, reads.lending.error, reads.endpoints.error],
      onRetry,
      ownerLabel,
      state: "error",
    };
  }
  const data = detailData(reads);
  if (data === undefined) {
    return { ownerLabel, state: "loading" };
  }
  const relatedEndpoints = data.endpoints.filter(
    (endpoint: PublicationEndpoint) => endpoint.instanceId === instanceId,
  );
  return {
    ...actions,
    actionError: actions.actionError,
    busy: actions.busy,
    connection: reads.connection.data,
    connectionError: reads.connection.isError,
    endpoints: relatedEndpoints,
    instance: data.instance,
    lending: data.lending,
    now,
    onRetryConnection: async (): Promise<void> => {
      await reads.connection.refetch();
    },
    ownerLabel,
    state: "ready",
  };
};

export const InstanceDetailContainer = (): ReactElement => {
  const { instanceId = "" } = useParams();
  const { owner, ownerLabel } = useConsoleScope();
  const [isDeleting, setIsDeleting] = useState(false);
  const reads = useInstanceDetailReads(owner, instanceId, isDeleting);
  const actions = useInstanceDetailActions({
    instanceId,
    instanceKey: reads.instanceKey,
    onDeleteFailed: (): void => setIsDeleting(false),
    onDeleteStarted: (): void => setIsDeleting(true),
    owner,
  });
  const now = useNow();
  const state = detailState({ actions, instanceId, now, owner, ownerLabel, reads });
  if (
    state.state === "ready" &&
    owner !== undefined &&
    !isInstanceForOwner(state.instance, owner)
  ) {
    return <Navigate replace={true} state={{ kind: "notfound" }} to="/error" />;
  }
  return <InstanceDetailPresentational {...state} />;
};
