import {
  type UseMutationResult,
  type UseQueryResult,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { type ReactElement, useState } from "react";
import type {
  AdminTemplate,
  ComputeHost,
  HostAdmin,
} from "../../../application/compute/hostAdmin.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { ApiQueryError, unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useNow } from "../../ui/DateTime/useNow.ts";
import { HostsPresentational } from "./HostsPresentational.tsx";
import type { DisableConfirmation, Listing, Update } from "./hostTypes.ts";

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

const hostOrTemplateKey = (update: Update): readonly string[] => {
  if (update.kind === "capacity" || update.kind === "maintenance") {
    return hostKey;
  }
  return templateKey;
};

interface HostData {
  readonly hosts: UseQueryResult<readonly ComputeHost[]>;
  readonly templates: UseQueryResult<readonly AdminTemplate[]>;
  readonly registrationVersion: number;
  readonly mutation: UseMutationResult<ComputeHost | AdminTemplate, Error, Update>;
}

const useHostData = (): HostData => {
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
  const [registrationVersion, setRegistrationVersion] = useState(0);
  const mutation = useMutation({
    mutationFn: async (update: Update): Promise<ComputeHost | AdminTemplate> =>
      perform(hostAdmin, update),
    onError: async (error: Error, update: Update): Promise<void> => {
      // 対象が消えていた（404）なら、一覧を読み直して消えた行を外す。
      if (
        error instanceof ApiQueryError &&
        apiErrorRoute(error.failure, "/")?.state.kind === "notfound"
      ) {
        await client.invalidateQueries({ queryKey: hostOrTemplateKey(update) });
      }
    },
    onSuccess: async (_updated: ComputeHost | AdminTemplate, update: Update): Promise<void> => {
      if (update.kind === "registration") {
        setRegistrationVersion((current) => current + 1);
      }
      await client.invalidateQueries({ queryKey: hostOrTemplateKey(update) });
    },
  });
  return { hosts, mutation, registrationVersion, templates };
};

interface DisableInteraction {
  readonly disableConfirmation?: DisableConfirmation;
  readonly onUpdate: (value: Update) => void;
}

const useDisableConfirmation = (apply: (value: Update) => void): DisableInteraction => {
  const [disableId, setDisableId] = useState<string | undefined>(undefined);
  const onUpdate = (update: Update): void => {
    if (update.kind === "enablement" && !update.value) {
      setDisableId(update.id);
      return;
    }
    apply(update);
  };
  if (disableId === undefined) {
    return { onUpdate };
  }
  const onCancel = (): void => setDisableId(undefined);
  const onConfirm = (): void => {
    onCancel();
    apply({ id: disableId, kind: "enablement", value: false });
  };
  const disableConfirmation: DisableConfirmation = { id: disableId, onCancel, onConfirm };
  return { disableConfirmation, onUpdate };
};

/**
 * エラー画面へ移すか。操作の対象が消えていた 404 は、画面の中で案内して一覧を読み直す。
 * 一覧そのものの取得の 404 と、認証・権限の失敗はエラー画面へ移す。
 */
const shouldRedirect = (error: ApiQueryError, isMutation: boolean): boolean => {
  const route = apiErrorRoute(error.failure, "/");
  if (route === undefined) {
    return false;
  }
  return !(isMutation && route.state.kind === "notfound");
};

export const HostsContainer = (): ReactElement => {
  const { hosts, mutation, registrationVersion, templates } = useHostData();
  const { disableConfirmation, onUpdate } = useDisableConfirmation(mutation.mutate);
  const now = useNow();
  const redirect = [hosts.error, templates.error, mutation.error].find(
    (error): error is ApiQueryError =>
      error instanceof ApiQueryError && shouldRedirect(error, error === mutation.error),
  );
  if (redirect !== undefined) {
    return <ApiErrorRedirect failure={redirect.failure} />;
  }
  return (
    <HostsPresentational
      busy={mutation.isPending}
      disableConfirmation={disableConfirmation}
      failure={optionalFailure(mutation.error)}
      hosts={listing(hosts)}
      now={now}
      onUpdate={onUpdate}
      registrationVersion={registrationVersion}
      saved={mutation.isSuccess}
      templates={listing(templates)}
    />
  );
};
