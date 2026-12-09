import type {
  PublicationEndpoint,
  PublicationPort,
} from "../../application/publication/endpoints.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

type WireEndpoint = components["schemas"]["Endpoint"];

const toEndpoint = (wire: WireEndpoint): PublicationEndpoint => ({
  activeOperationId: wire.activeOperationId ?? undefined,
  dns: wire.dns,
  id: wire.id,
  instanceId: wire.instanceId,
  port: wire.port,
  publicName: wire.publicName,
  route: wire.route,
  tls: wire.tls,
});

export const createPublicationApi = (client: ApiClient): PublicationPort => ({
  listEndpoints: (borrowerId: string): ReturnType<PublicationPort["listEndpoints"]> =>
    sendApiRequest(
      () =>
        client.request("get", "/borrowers/{borrowerId}/endpoints", {
          params: { path: { borrowerId } },
        }),
      ({ items }) => items.map(toEndpoint),
    ),
});
