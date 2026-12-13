import { useQueries, useQuery } from "@tanstack/react-query";
import { adminOrganizationsOptions, adminUsersOptions } from "../../../api/identity.ts";
import {
  adminLendingEndpointsOptions,
  adminLendingInstancesOptions,
  adminLendingsOptions,
  type BorrowerLending,
} from "../../../api/lending.ts";
import type { SelectOption } from "../../../components/ui/Field/Select.tsx";
import { useMe } from "../../identity/public.ts";
import type {
  HistoryLending,
  HistoryResourceKind,
  NamedHistoryResource,
  Operation,
} from "../../operation/public.ts";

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

const toHistoryLending = (lending: BorrowerLending): HistoryLending => ({
  borrower: { id: lending.borrowerId, kind: lending.borrowerKind },
  expiresAt: lending.expiresAt,
  id: lending.id,
});

const useDirectory = (): HistoryDirectory => {
  const { data: me } = useMe();
  const isOwner = me?.role === "owner";
  const people = useQuery({ ...adminUsersOptions(), enabled: isOwner });
  const organizations = useQuery({ ...adminOrganizationsOptions(), enabled: isOwner });
  const lendings = useQuery({ ...adminLendingsOptions(), enabled: isOwner });
  return {
    lendings: lendings.data?.map(toHistoryLending) ?? [],
    organizations: organizations.data ?? [],
    people: people.data?.map(({ displayName, id }) => ({ id, name: displayName })) ?? [],
  };
};

const useResourceNames = (
  operations: readonly Operation[],
): ReadonlyMap<string, readonly NamedHistoryResource[] | undefined> => {
  const { data: me } = useMe();
  const isOwner = me?.role === "owner";
  const groups = resourceGroups(operations);
  const instanceGroups = groups.filter(({ kind }) => kind === "instance");
  const endpointGroups = groups.filter(({ kind }) => kind === "endpoint");
  const instances = useQueries({
    queries: instanceGroups.map(({ lendingId }) => ({
      ...adminLendingInstancesOptions(lendingId),
      enabled: isOwner,
      retry: false,
    })),
  });
  const endpoints = useQueries({
    queries: endpointGroups.map(({ lendingId }) => ({
      ...adminLendingEndpointsOptions(lendingId),
      enabled: isOwner,
      retry: false,
    })),
  });
  return new Map<string, readonly NamedHistoryResource[] | undefined>([
    ...instanceGroups.map(
      ({ lendingId }, index) => [groupKey(lendingId, "instance"), instances[index]?.data] as const,
    ),
    ...endpointGroups.map(
      ({ lendingId }, index) =>
        [
          groupKey(lendingId, "endpoint"),
          endpoints[index]?.data?.map(({ id, publicName }) => ({ id, name: publicName })),
        ] as const,
    ),
  ]);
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
  const directory = useDirectory();
  const resources = useResourceNames(operations);
  const borrower = (ref: BorrowerRef): string | undefined =>
    toBorrowerName(ref, directory.people, directory.organizations);
  const lendingOptions = directory.lendings.flatMap(({ borrower: ref, expiresAt, id }) => {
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
      return nameOf(directory.people, operation.requestedBy) ?? "利用者（名称不明）";
    },
    target: (operation: Operation): string =>
      targetLabel(operation, resources, borrower(operation.borrower)),
  };
};

export type { HistoryNames };
