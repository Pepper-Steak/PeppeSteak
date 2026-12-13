// biome-ignore-all lint/style/noExcessiveLinesPerFile: ADR に従い、このコンテキストの通信とキャッシュ定義を一箇所に置く。
import type { QueryKey } from "@tanstack/react-query";
import type { ApiResponse, ApiResult } from "./client.ts";
import { type ApiClient, browserApiClient, sendApiRequest } from "./client.ts";
import { type ActionNotice as LenderAction, type Operation, toOperation } from "./operation.ts";
import { ownerQueryKey, type QueryOwner } from "./queryKeys.ts";
import { type ApiQueryOptions, apiQueryOptions } from "./queryOptions.ts";
import type { components, paths } from "./schema.gen.ts";

interface BorrowerRegistrationPort {
  readonly issueInvitation: (displayName: string) => Promise<ApiResult<IssuedInvitation>>;
  readonly createPersonalLending: (
    userId: string,
    terms: PersonalRegistrationTerms,
  ) => Promise<ApiResult<string>>;
}

interface IssuedInvitation {
  readonly userId: string;
  readonly token: string;
  readonly expiresAt: string;
}

interface PersonalRegistrationTerms {
  readonly expiresAt: string;
  readonly limits: LendingLimits;
}

interface ConsoleLending {
  readonly kind: "present";
  readonly status: LendingStatus;
  readonly expiresAt: string;
  readonly limits: LendingLimits;
  readonly usage: LendingLimits;
}

type ConsoleLendingStatus = LendingStatus | "none";

interface ConsoleReads {
  readonly getLending: (
    borrowerId: string,
  ) => Promise<ApiResult<ConsoleLending | NoConsoleLending>>;
}

interface NoConsoleLending {
  readonly kind: "none";
}

interface BorrowerInstance {
  readonly id: string;
  readonly name: string;
  readonly configuredDiskGiB: number | undefined;
  readonly power: "running" | "stopped" | "unknown";
}

interface BorrowerLending {
  readonly expiresAt: string;
  readonly limits: LendingLimits;
  readonly id: string;
  readonly borrowerId: string;
  readonly borrowerKind: "user" | "organization";
  readonly status: LendingStatus;
  readonly usage: LendingLimits;
  readonly name?: string | undefined;
}

type LendingStatus = components["schemas"]["LendingStatus"];

interface LenderBorrowersPort {
  readonly list: () => Promise<ApiResult<readonly BorrowerLending[]>>;
  readonly get: (lendingId: string) => Promise<ApiResult<BorrowerLending>>;
  readonly updateTerms: (
    lendingId: string,
    patch: LendingTermsPatch,
  ) => Promise<ApiResult<BorrowerLending>>;
  readonly act: (action: LendingAction, key: string) => Promise<ApiResult<Operation>>;
}

interface LendingTermsPatch {
  readonly expiresAt?: string;
  readonly limits?: LendingLimits;
}

type LendingLimits = components["schemas"]["Quota"];

type LendingAction =
  | { readonly kind: "pause" | "resume"; readonly lendingId: string }
  | { readonly kind: "delete"; readonly instanceId: string };

interface LendingDeadline {
  readonly id: string;
  readonly borrower: string;
  readonly status: LendingStatus;
  readonly expiresAt: string;
}

interface LendingAdminPort {
  readonly createForOrganization: (
    organizationId: string,
    terms: LendingTerms,
  ) => Promise<ApiResult<LendingSummary>>;
}

type LendingSummary = Pick<
  BorrowerLending,
  "id" | "borrowerKind" | "borrowerId" | "status" | "expiresAt"
>;

interface LendingTerms {
  readonly limits: LendingLimits;
  readonly expiresAt: string;
}

interface LendingEndImpact {
  readonly name: string;
  readonly id: string;
  readonly status: LendingStatus;
  readonly instances: readonly string[];
  readonly publications: readonly string[];
}

interface LendingEndPort {
  readonly end: (lendingId: string, key: string) => Promise<ApiResult<Operation>>;
}

const borrowerRegistrationApi: BorrowerRegistrationPort = {
  issueInvitation: (displayName: string): Promise<ApiResult<IssuedInvitation>> =>
    sendApiRequest(
      () => browserApiClient.request("post", "/admin/users", { body: { displayName } }),
      ({ user, invitation }) => ({
        expiresAt: invitation.expiresAt,
        token: invitation.token,
        userId: user.id,
      }),
    ),
  createPersonalLending: (
    userId: string,
    terms: PersonalRegistrationTerms,
  ): Promise<ApiResult<string>> =>
    sendApiRequest(
      () => requestCreateLending(browserApiClient, { id: userId, kind: "user" }, terms),
      ({ id }) => id,
    ),
};

const notFound = 404;

const consoleReads: ConsoleReads = {
  getLending: async (borrowerId: string): Promise<ApiResult<ConsoleLending | NoConsoleLending>> => {
    const result = await sendApiRequest(
      () =>
        browserApiClient.request("get", "/borrowers/{borrowerId}/lending", {
          params: { path: { borrowerId } },
        }),
      ({ status, expiresAt, limits, usage }) => ({
        expiresAt,
        kind: "present" as const,
        limits,
        status,
        usage,
      }),
    );
    if (
      result.kind === "problem" &&
      result.status === notFound &&
      result.code === "lending.not_found"
    ) {
      return { data: { kind: "none" }, kind: "success" };
    }
    return result;
  },
};

const toLending = (wire: components["schemas"]["Lending"]): BorrowerLending => ({
  borrowerId: wire.borrower.id,
  borrowerKind: wire.borrower.kind,
  expiresAt: wire.expiresAt,
  id: wire.id,
  limits: wire.limits,
  status: wire.status,
  usage: wire.usage,
});

const sendAction = (
  client: ApiClient,
  action: LendingAction,
  key: string,
): Promise<ApiResult<Operation>> => {
  const header = { "Idempotency-Key": key };
  if (action.kind === "delete") {
    const params = { header, path: { instanceId: action.instanceId } };
    return sendApiRequest(
      () => client.request("delete", "/admin/instances/{instanceId}", { params }),
      toOperation,
    );
  }
  const params = { header, path: { lendingId: action.lendingId } };
  if (action.kind === "pause") {
    return sendApiRequest(
      () => client.request("post", "/admin/lendings/{lendingId}/pause", { params }),
      toOperation,
    );
  }
  return sendApiRequest(
    () => client.request("post", "/admin/lendings/{lendingId}/resume", { params }),
    toOperation,
  );
};

interface AdminLendingInstance {
  readonly id: string;
  readonly name: string;
  readonly sizeId: string;
  readonly power: BorrowerInstance["power"];
}

interface AdminLendingEndpoint {
  readonly id: string;
  readonly publicName: string;
}

const listAdminLendingInstances = (
  client: ApiClient,
  lendingId: string,
): Promise<ApiResult<readonly AdminLendingInstance[]>> =>
  sendApiRequest(
    () => requestLendingInstances(client, lendingId),
    ({ items }) =>
      items.map(({ id, name, sizeId, observedState }) => ({
        id,
        name,
        power: observedState,
        sizeId,
      })),
  );

const listAdminLendingEndpoints = (
  client: ApiClient,
  lendingId: string,
): Promise<ApiResult<readonly AdminLendingEndpoint[]>> =>
  sendApiRequest(
    () => requestLendingEndpoints(client, lendingId),
    ({ items }) => items.map(({ id, publicName }) => ({ id, publicName })),
  );

const lenderBorrowerApi: LenderBorrowersPort = {
  act: (action: LendingAction, key: string): Promise<ApiResult<Operation>> =>
    sendAction(browserApiClient, action, key),
  get: (lendingId: string): Promise<ApiResult<BorrowerLending>> =>
    sendApiRequest(() => requestLending(browserApiClient, lendingId), toLending),
  updateTerms: (lendingId: string, patch: LendingTermsPatch): Promise<ApiResult<BorrowerLending>> =>
    sendApiRequest(
      () =>
        browserApiClient.request("patch", "/admin/lendings/{lendingId}", {
          body: patch,
          params: { path: { lendingId } },
        }),
      toLending,
    ),
  list: (): Promise<ApiResult<readonly BorrowerLending[]>> =>
    sendApiRequest(
      () => requestLendings(browserApiClient),
      ({ items }) => items.map(toLending),
    ),
};

const listActions = (client: ApiClient): Promise<ApiResult<readonly LenderAction[]>> =>
  sendApiRequest(
    () => requestActions(client),
    ({ items }) =>
      items.map(({ detectedAt, details, id, reason, summary, target }) => ({
        detectedAt,
        details,
        id,
        reason,
        summary,
        target: target.name ?? target.id ?? target.type,
      })),
  );

const lendingAdmin: LendingAdminPort = {
  createForOrganization: (
    organizationId: string,
    { limits, expiresAt }: LendingTerms,
  ): Promise<ApiResult<LendingSummary>> =>
    sendApiRequest(
      () =>
        requestCreateLending(
          browserApiClient,
          { id: organizationId, kind: "organization" },
          { expiresAt, limits },
        ),
      toLending,
    ),
};

const lendingEndApi: LendingEndPort = {
  end: (lendingId: string, key: string): Promise<ApiResult<Operation>> =>
    sendApiRequest(
      () =>
        browserApiClient.request("post", "/admin/lendings/{lendingId}/terminate", {
          params: { header: { "Idempotency-Key": key }, path: { lendingId } },
        }),
      toOperation,
    ),
};

const requestLendings = (
  client: ApiClient,
): Promise<
  ApiResponse<paths["/admin/lendings"]["get"]["responses"][200]["content"]["application/json"]>
> => client.request("get", "/admin/lendings");

const requestActions = (
  client: ApiClient,
): Promise<
  ApiResponse<
    paths["/admin/action-required"]["get"]["responses"][200]["content"]["application/json"]
  >
> => client.request("get", "/admin/action-required");

const requestLending = (
  client: ApiClient,
  lendingId: string,
): Promise<
  ApiResponse<
    paths["/admin/lendings/{lendingId}"]["get"]["responses"][200]["content"]["application/json"]
  >
> => client.request("get", "/admin/lendings/{lendingId}", { params: { path: { lendingId } } });

const requestLendingInstances = (
  client: ApiClient,
  lendingId: string,
): Promise<
  ApiResponse<
    paths["/admin/lendings/{lendingId}/instances"]["get"]["responses"][200]["content"]["application/json"]
  >
> =>
  client.request("get", "/admin/lendings/{lendingId}/instances", {
    params: { path: { lendingId } },
  });

const requestLendingEndpoints = (
  client: ApiClient,
  lendingId: string,
): Promise<
  ApiResponse<
    paths["/admin/lendings/{lendingId}/endpoints"]["get"]["responses"][200]["content"]["application/json"]
  >
> =>
  client.request("get", "/admin/lendings/{lendingId}/endpoints", {
    params: { path: { lendingId } },
  });

const lendingKey = (owner: QueryOwner): QueryKey => ownerQueryKey("lending", owner, "home");
const adminLendingsKey = ["lending", "admin-lendings"] as const;
const adminLendingKey = (id: string): readonly [...typeof adminLendingsKey, "detail", string] => [
  ...adminLendingsKey,
  "detail",
  id,
];
const adminLendingInstancesKey = (
  id: string,
): readonly [...ReturnType<typeof adminLendingKey>, "instances"] => [
  ...adminLendingKey(id),
  "instances",
];

const lendingOptions = (owner: QueryOwner): ApiQueryOptions<ConsoleLending | NoConsoleLending> =>
  apiQueryOptions(lendingKey(owner), () => consoleReads.getLending(owner.id));

const lenderActionsOptions = (viewerId: string): ApiQueryOptions<readonly LenderAction[]> =>
  apiQueryOptions(ownerQueryKey("lending", { id: viewerId, kind: "user" }, "action-required"), () =>
    listActions(browserApiClient),
  );

const adminLendingsOptions = (): ApiQueryOptions<readonly BorrowerLending[]> =>
  apiQueryOptions(adminLendingsKey, () => lenderBorrowerApi.list());

const adminLendingOptions = (id: string): ApiQueryOptions<BorrowerLending> =>
  apiQueryOptions(adminLendingKey(id), () => lenderBorrowerApi.get(id));

const adminLendingInstancesOptions = (
  id: string,
): ApiQueryOptions<readonly AdminLendingInstance[]> =>
  apiQueryOptions(adminLendingInstancesKey(id), () =>
    listAdminLendingInstances(browserApiClient, id),
  );

const adminLendingEndpointsOptions = (
  id: string,
): ApiQueryOptions<readonly AdminLendingEndpoint[]> =>
  apiQueryOptions([...adminLendingKey(id), "endpoints"], () =>
    listAdminLendingEndpoints(browserApiClient, id),
  );

const requestCreateLending = (
  client: ApiClient,
  borrower: components["schemas"]["BorrowerRef"],
  terms: LendingTerms,
): Promise<ApiResponse<components["schemas"]["Lending"]>> =>
  client.request("post", "/admin/lendings", { body: { borrower, ...terms } });

const lendingKeys = {
  borrower: lendingKey,
  adminList: adminLendingsKey,
  adminDetail: adminLendingKey,
  adminInstances: adminLendingInstancesKey,
} as const;

type Lending = ConsoleLending | NoConsoleLending;

export type {
  AdminLendingInstance,
  BorrowerInstance,
  BorrowerLending,
  BorrowerRegistrationPort,
  ConsoleLending,
  ConsoleLendingStatus,
  ConsoleReads,
  IssuedInvitation,
  LenderBorrowersPort,
  Lending,
  LendingAction,
  LendingAdminPort,
  LendingDeadline,
  LendingEndImpact,
  LendingEndPort,
  LendingLimits,
  LendingStatus,
  LendingSummary,
  LendingTerms,
  LendingTermsPatch,
  NoConsoleLending,
  PersonalRegistrationTerms,
};

export {
  adminLendingEndpointsOptions,
  adminLendingInstancesOptions,
  adminLendingOptions,
  adminLendingsOptions,
  borrowerRegistrationApi,
  consoleReads,
  lenderActionsOptions,
  lenderBorrowerApi,
  lendingAdmin,
  lendingEndApi,
  lendingKeys,
  lendingOptions,
};
