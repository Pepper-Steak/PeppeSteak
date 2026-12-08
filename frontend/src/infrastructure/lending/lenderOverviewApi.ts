import type { LenderOverview } from "../../application/lending/lenderOverview.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";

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
  listDeadlines: (): ReturnType<LenderOverview["listDeadlines"]> =>
    sendApiRequest(
      () => client.request("get", "/admin/lendings"),
      ({ items }) =>
        items.map(({ borrower, expiresAt, id, status }) => ({
          borrower: borrower.id,
          expiresAt,
          id,
          status,
        })),
    ),
});

export { createLenderOverview };
