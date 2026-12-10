// biome-ignore-all lint/security/noSecrets: Japanese application copy does not contain secrets.
import type { ComputeInstance } from "../../application/compute/instances.ts";
import type { PublicationEndpoint } from "../../application/publication/endpoints.ts";
import { inspectReadiness } from "../../application/publication/publications.ts";
import type { SelectOption } from "../ui/Field/Select.tsx";
import type { PublicationList, PublicationNotice, PublicationRow } from "./publicationProps.ts";
import type { PublicationOperations } from "./usePublicationOperations.ts";
import type { PublicationPageReads } from "./usePublicationPageReads.ts";

const publicationPageError = (reads: PublicationPageReads): Error | null =>
  reads.lending.error ?? reads.endpoints.error ?? reads.names.error ?? reads.instances.error;

const publicationRow = (
  endpoint: PublicationEndpoint,
  instances: readonly ComputeInstance[],
  remove: PublicationOperations["remove"],
): PublicationRow => {
  const displayName =
    instances.find(({ id }) => id === endpoint.instanceId)?.name ?? endpoint.instanceId;
  return {
    id: endpoint.id,
    name: endpoint.publicName,
    onRemove: (): void => remove(endpoint),
    status: inspectReadiness(endpoint),
    target: `${displayName}:${endpoint.port}`,
  };
};

const publicationList = (
  reads: PublicationPageReads,
  remove: PublicationOperations["remove"],
): PublicationList => {
  const { endpoints, instances, names } = reads;
  const error = endpoints.error ?? names.error;
  if (error !== null) {
    return { message: error.message, status: "error" };
  }
  if (endpoints.data === undefined || names.data === undefined) {
    return { status: "loading" };
  }
  if (endpoints.data.length === 0) {
    return { status: "empty" };
  }
  return {
    rows: endpoints.data.map((endpoint) => publicationRow(endpoint, instances.data ?? [], remove)),
    status: "ready",
  };
};

const availableVmOptions = (instances: readonly ComputeInstance[]): readonly SelectOption[] =>
  instances
    .filter(({ lifecycle }) => lifecycle === "ready")
    .map(({ id, name }) => ({ label: name, value: id }));

const enabledNotice = (
  reads: PublicationPageReads,
  operation: PublicationOperations,
): PublicationNotice | undefined => {
  if (operation.notice !== undefined) {
    const { isBusy, notice, undo } = operation;
    if (
      !isBusy &&
      reads.lending.data?.kind === "present" &&
      reads.lending.data.status === "active" &&
      undo !== undefined
    ) {
      return { ...notice, onUndo: undo };
    }
    return notice;
  }
  if (reads.instances.error !== null) {
    return { kind: "error", title: "対象 VM を取得できませんでした。再読み込みしてください。" };
  }
  if (reads.lending.error !== null) {
    return { kind: "error", title: "貸出の状態を確認できませんでした。再読み込みしてください。" };
  }
  return undefined;
};

const refreshPublicationReads = async (reads: PublicationPageReads): Promise<void> => {
  await Promise.all([
    reads.endpoints.refetch(),
    reads.instances.refetch(),
    reads.lending.refetch(),
    reads.names.refetch(),
  ]);
};

export {
  availableVmOptions,
  enabledNotice,
  publicationList,
  publicationPageError,
  refreshPublicationReads,
};
