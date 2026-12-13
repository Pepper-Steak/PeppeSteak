import { useQuery } from "@tanstack/react-query";
import {
  type AdminUser,
  adminOrganizationsOptions,
  adminUsersOptions,
  type Organization,
} from "../../api/identity.ts";
import { adminLendingsOptions, type BorrowerLending } from "../../api/lending.ts";

interface LendingRead<Data> {
  readonly data: Data | undefined;
  readonly error: Error | undefined;
  readonly refetch: () => void;
}

const namesByBorrower = (
  users: readonly AdminUser[],
  organizations: readonly Organization[],
): Map<string, string> => {
  const names = new Map<string, string>();
  for (const user of users) {
    names.set(`user:${user.id}`, user.displayName);
  }
  for (const organization of organizations) {
    names.set(`organization:${organization.id}`, organization.name);
  }
  return names;
};

const useNamedLendings = (): LendingRead<readonly BorrowerLending[]> => {
  const lendings = useQuery(adminLendingsOptions());
  const hasLendings = (lendings.data?.length ?? 0) > 0;
  const users = useQuery({ ...adminUsersOptions(), enabled: hasLendings });
  const organizations = useQuery({ ...adminOrganizationsOptions(), enabled: hasLendings });
  const areNamesPending = [users.status, organizations.status].includes("pending");
  if (lendings.data === undefined || (hasLendings && areNamesPending)) {
    return { data: undefined, error: lendings.error ?? undefined, refetch: lendings.refetch };
  }
  const names = namesByBorrower(users.data ?? [], organizations.data ?? []);
  const data = lendings.data.map((lending) => ({
    ...lending,
    name: names.get(`${lending.borrowerKind}:${lending.borrowerId}`),
  }));
  return { data, error: lendings.error ?? undefined, refetch: lendings.refetch };
};

export type { LendingRead };
export { useNamedLendings };
