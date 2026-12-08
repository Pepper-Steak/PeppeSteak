import { type UseQueryResult, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type {
  AdminTemplate,
  ComputeHost,
  HostAdmin,
} from "../../../application/compute/hostAdmin.ts";
import { ApiQueryError, unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { HostsPresentational } from "./HostsPresentational.tsx";
import type { Listing, Update } from "./hostTypes.ts";

const hostKey = ["compute", "admin-hosts"] as const;
const templateKey = ["compute", "admin-templates"] as const;
const messages = new Map<string, string>([
  [
    "compute_host.capacity_below_allocated",
    "貸出容量を割当済みの使用量より小さくすることはできません。",
  ],
  ["compute_host.not_found", "提供ホストが見つかりません。"],
  ["template.not_found", "テンプレートが見つかりません。"],
  ["template.source_not_found", "指定した VMID のテンプレートが提供ホストにありません。"],
]);

const failureMessage = (error: Error): string => {
  if (error instanceof ApiQueryError && error.failure.kind === "problem") {
    return messages.get(error.failure.code) ?? error.message;
  }
  return error.message;
};

const optionalFailure = (error: Error | null): string | undefined => {
  if (error !== null) {
    return failureMessage(error);
  }
  return undefined;
};

const listing = <T,>(query: UseQueryResult<readonly T[]>): Listing<T> => {
  if (query.isPending) {
    return { status: "loading" };
  }
  if (query.isError) {
    const onRetry = (): void => {
      query.refetch().catch(() => undefined);
    };
    return { message: failureMessage(query.error), onRetry, status: "error" };
  }
  if (query.data.length === 0) {
    return { status: "empty" };
  }
  return { items: query.data, status: "ready" };
};

const perform = async (api: HostAdmin, update: Update): Promise<ComputeHost | AdminTemplate> => {
  switch (update.kind) {
    case "capacity":
      return unwrapApiResult(await api.updateHost(update.id, { capacity: update.value }));
    case "maintenance":
      return unwrapApiResult(await api.updateHost(update.id, { maintenance: update.value }));
    case "registration":
      return unwrapApiResult(await api.registerTemplate(update.name, update.sources));
    case "enablement":
      return unwrapApiResult(await api.updateTemplate(update.id, update.value));
    default:
      throw new Error("未対応の操作です。");
  }
};

export const HostsContainer = (): ReactElement => {
  const { hostAdmin } = useApiUseCases();
  const client = useQueryClient();
  const hosts = useQuery({
    queryFn: async () => unwrapApiResult(await hostAdmin.listHosts()),
    queryKey: hostKey,
  });
  const templates = useQuery({
    queryFn: async () => unwrapApiResult(await hostAdmin.listTemplates()),
    queryKey: templateKey,
  });
  const mutation = useMutation({
    mutationFn: async (update: Update): Promise<ComputeHost | AdminTemplate> =>
      perform(hostAdmin, update),
    onSuccess: async (_updated: ComputeHost | AdminTemplate, update: Update): Promise<void> => {
      if (update.kind === "capacity" || update.kind === "maintenance") {
        await client.invalidateQueries({ queryKey: hostKey });
      } else {
        await client.invalidateQueries({ queryKey: templateKey });
      }
    },
  });
  const onUpdate = (update: Update): void => {
    mutation.mutate(update);
  };
  const failure = optionalFailure(mutation.error);
  return (
    <HostsPresentational
      busy={mutation.isPending}
      failure={failure}
      hosts={listing(hosts)}
      onUpdate={onUpdate}
      saved={mutation.isSuccess}
      templates={listing(templates)}
    />
  );
};
