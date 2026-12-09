import type { ApiResult } from "../api/ApiResult.ts";

export interface PublicationEndpoint {
  readonly id: string;
  readonly publicName: string;
  readonly instanceId: string;
  readonly port: number;
  readonly dns: "pending" | "ready" | "failed";
  readonly route: "pending" | "ready" | "failed";
  readonly tls: "pending" | "ready" | "failed";
  readonly activeOperationId: string | undefined;
}

export interface PublicationPort {
  readonly listEndpoints: (
    borrowerId: string,
  ) => Promise<ApiResult<readonly PublicationEndpoint[]>>;
}

export interface PublicationUseCases {
  readonly listEndpoints: (
    borrowerId: string,
  ) => Promise<ApiResult<readonly PublicationEndpoint[]>>;
}

export const createPublicationUseCases = (port: PublicationPort): PublicationUseCases => ({
  listEndpoints: port.listEndpoints,
});
