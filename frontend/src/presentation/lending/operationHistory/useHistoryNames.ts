import { type UseQueryResult, useQueries, useQuery } from "@tanstack/react-query";
import type { ApiResult } from "../../../application/api/ApiResult.ts";
import type {
  HistoryLending,
  HistoryResourceKind,
  NamedHistoryResource,
} from "../../../application/operation/history.ts";
import type { Operation } from "../../../application/operation/operation.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useMe } from "../../identity/useMe.ts";
import { itemQueryKey, ownerQueryKey } from "../../query/queryKeys.ts";
import type { SelectOption } from "../../ui/Field/Select.tsx";

type BorrowerRef = Operation["borrower"];

interface ResourceGroup {
  readonly lendingId: string;
  readonly kind: HistoryResourceKind;
}

interface HistoryNames {
  readonly lendingOptions: readonly SelectOption[];
  readonly lending: (operation: Operation) => string;
  readonly requester: (operation: Operation) => string;
  readonly target: (operation: Operation) => string;
}

const all = { label: "すべて", value: "" };
const nameOf = (
  entries: readonly NamedHistoryResource[] | undefined,
  id: string,
): string | undefined => entries?.find((item) => item.id === id)?.name;
const namesIfAvailable = <T>(result: ApiResult<readonly T[]>): readonly T[] => {
  if (result.kind === "success") {
    return result.data;
  }
  return [];
};

const resourceGroups = (operations: readonly Operation[]): readonly ResourceGroup[] => {
  const groups = new Map<string, ResourceGroup>();
  for (const operation of operations) {
    const { lendingId, target } = operation;
    if (target.type !== "lending") {
      groups.set(groupKey(lendingId, target.type), { kind: target.type, lendingId });
    }
  }
  return Array.from(groups.values());
};

const groupKey = (id: string, kind: HistoryResourceKind): string => JSON.stringify([id, kind]);

const toBorrowerName = (
  borrower: BorrowerRef,
  people: readonly NamedHistoryResource[],
  organizations: readonly NamedHistoryResource[],
): string | undefined => {
  if (borrower.kind === "organization") {
    return nameOf(organizations, borrower.id);
  }
  return nameOf(people, borrower.id);
};

interface HistoryDirectory {
  readonly people: readonly NamedHistoryResource[];
  readonly organizations: readonly NamedHistoryResource[];
  readonly lendings: readonly HistoryLending[];
}

const useDirectory = (): UseQueryResult<HistoryDirectory> => {
  const {
    operationHistory: { names },
  } = useApiUseCases();
  const { data: me } = useMe();
  const owner = { id: me?.id ?? "", kind: "user" } as const;
  return useQuery({
    enabled: me?.role === "owner",
    queryFn: async (): Promise<HistoryDirectory> => {
      const [people, organizations, lendings] = await Promise.all([
        names.users(),
        names.organizations(),
        names.lendings(),
      ]);
      return {
        lendings: namesIfAvailable(lendings),
        organizations: namesIfAvailable(organizations),
        people: namesIfAvailable(people),
      };
    },
    queryKey: ownerQueryKey("lending", owner, "history-names"),
  });
};

const useResourceNames = (
  operations: readonly Operation[],
): ReadonlyMap<string, readonly NamedHistoryResource[] | undefined> => {
  const {
    operationHistory: { names },
  } = useApiUseCases();
  const { data: me } = useMe();
  const owner = { id: me?.id ?? "", kind: "user" } as const;
  const groups = resourceGroups(operations);
  const results = useQueries({
    queries: groups.map(({ kind, lendingId }) => ({
      enabled: me?.role === "owner",
      queryFn: async () => unwrapApiResult(await names.resources(lendingId, kind)),
      queryKey: itemQueryKey("lending", owner, "history-resource-names", groupKey(lendingId, kind)),
      retry: false,
    })),
  });
  return new Map(
    groups.map(({ kind, lendingId }, index) => [groupKey(lendingId, kind), results[index]?.data]),
  );
};

const targetLabel = (
  operation: Operation,
  resources: ReadonlyMap<string, readonly NamedHistoryResource[] | undefined>,
  lenderName: string | undefined,
): string => {
  const { lendingId, target } = operation;
  if (target.type === "lending") {
    return lenderName ?? "貸出（名称不明）";
  }
  const label = nameOf(resources.get(groupKey(lendingId, target.type)), target.id);
  if (label !== undefined) {
    return label;
  }
  if (target.type === "instance") {
    return "VM（名称不明）";
  }
  return "公開サービス（名称不明）";
};

export const useHistoryNames = (operations: readonly Operation[]): HistoryNames => {
  const { data } = useDirectory();
  const resources = useResourceNames(operations);
  const borrower = (ref: BorrowerRef): string | undefined =>
    toBorrowerName(ref, data?.people ?? [], data?.organizations ?? []);
  const lendingOptions = (data?.lendings ?? []).flatMap(({ borrower: ref, expiresAt, id }) => {
    const name = borrower(ref);
    if (name === undefined) {
      return [];
    }
    return [{ label: `${name}（期限 ${expiresAt.slice(0, 10)}）`, value: id }];
  });
  return {
    lending: (operation: Operation): string => borrower(operation.borrower) ?? "貸出（名称不明）",
    lendingOptions: [all, ...lendingOptions],
    requester: (operation: Operation): string => {
      if (operation.requestedBy === undefined) {
        return "Worker";
      }
      return nameOf(data?.people, operation.requestedBy) ?? "利用者（名称不明）";
    },
    target: (operation: Operation): string =>
      targetLabel(operation, resources, borrower(operation.borrower)),
  };
};

export type { HistoryNames };
