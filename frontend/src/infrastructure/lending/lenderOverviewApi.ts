import type { LenderOverview } from "../../application/lending/lenderOverview.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

type BorrowerRef = components["schemas"]["BorrowerRef"];

const borrowerKey = ({ id, kind }: BorrowerRef): string => `${kind}:${id}`;

const borrowerNames = async (client: ApiClient): Promise<ReadonlyMap<string, string>> => {
  const [users, organizations] = await Promise.all([
    sendApiRequest(
      () => client.request("get", "/admin/users"),
      ({ items }) => items,
    ),
    sendApiRequest(
      () => client.request("get", "/admin/organizations"),
      ({ items }) => items,
    ),
  ]);
  const names = new Map<string, string>();
  if (users.kind === "success") {
    for (const { displayName, id } of users.data) {
      names.set(borrowerKey({ id, kind: "user" }), displayName);
    }
  }
  if (organizations.kind === "success") {
    for (const { id, name } of organizations.data) {
      names.set(borrowerKey({ id, kind: "organization" }), name);
    }
  }
  return names;
};

const unknownBorrower = ({ id, kind }: BorrowerRef): string => {
  if (kind === "organization") {
    return `組織（表示名不明、ID: ${id}）`;
  }
  return `利用者（表示名不明、ID: ${id}）`;
};

const readDeadlines = async (client: ApiClient): ReturnType<LenderOverview["listDeadlines"]> => {
  const lending = await sendApiRequest(
    () => client.request("get", "/admin/lendings"),
    ({ items }) => items,
  );
  if (lending.kind !== "success") {
    return lending;
  }
  if (lending.data.length === 0) {
    return { data: [], kind: "success" };
  }
  const names = await borrowerNames(client);
  return {
    data: lending.data.map(({ borrower, expiresAt, id, status }) => ({
      borrower: names.get(borrowerKey(borrower)) ?? unknownBorrower(borrower),
      expiresAt,
      id,
      status,
    })),
    kind: "success",
  };
};

const createLenderOverview = (client: ApiClient): LenderOverview => ({
  listActions: (): ReturnType<LenderOverview["listActions"]> =>
    sendApiRequest(
      () => client.request("get", "/admin/action-required"),
      ({ items }) =>
        items.map(({ detectedAt, details, id, reason, summary, target }) => ({
          detectedAt,
          details,
          id,
          reason,
          summary,
          target: target.name ?? target.id ?? target.type,
        })),
    ),
  listCapacity: (): ReturnType<LenderOverview["listCapacity"]> =>
    sendApiRequest(
      () => client.request("get", "/admin/compute-hosts"),
      ({ items }) =>
        items.map(({ allocated, capacity, id, name, status }) => ({
          allocated,
          capacity,
          id,
          name,
          status,
        })),
    ),
  listDeadlines: (): ReturnType<LenderOverview["listDeadlines"]> => readDeadlines(client),
});

export { createLenderOverview };
