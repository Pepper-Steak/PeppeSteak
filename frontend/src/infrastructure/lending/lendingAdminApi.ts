import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  LendingAdminPort,
  LendingSummary,
  LendingTerms,
} from "../../application/lending/lendingAdmin.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

const toSummary = ({
  id,
  borrower,
  status,
  expiresAt,
}: components["schemas"]["Lending"]): LendingSummary => ({
  borrowerId: borrower.id,
  borrowerKind: borrower.kind,
  expiresAt,
  id,
  status,
});

export const createLendingAdminApi = (client: ApiClient): LendingAdminPort => ({
  createForOrganization: (
    organizationId: string,
    { limits, expiresAt }: LendingTerms,
  ): Promise<ApiResult<LendingSummary>> =>
    sendApiRequest(
      () =>
        client.request("post", "/admin/lendings", {
          body: { borrower: { id: organizationId, kind: "organization" }, expiresAt, limits },
        }),
      toSummary,
    ),
  list: (): Promise<ApiResult<readonly LendingSummary[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/lendings"),
      ({ items }) => items.map(toSummary),
    ),
});
