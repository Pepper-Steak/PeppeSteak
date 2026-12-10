import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  AdminTemplate,
  ComputeHost,
  HostAdmin,
  HostResources,
  TemplateSource,
} from "../../application/compute/hostAdmin.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";

export const createHostAdmin = (client: ApiClient): HostAdmin => ({
  listHosts: (): Promise<ApiResult<readonly ComputeHost[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/compute-hosts"),
      ({ items }) => items,
    ),
  listTemplates: (): Promise<ApiResult<readonly AdminTemplate[]>> =>
    sendApiRequest(
      () => client.request("get", "/admin/templates"),
      ({ items }) => items,
    ),
  registerTemplate: (
    name: string,
    sources: readonly TemplateSource[],
  ): Promise<ApiResult<AdminTemplate>> =>
    sendApiRequest(
      () => client.request("post", "/admin/templates", { body: { name, sources: [...sources] } }),
      (value) => value,
    ),
  updateHost: (
    computeHostId: string,
    body: { readonly capacity: HostResources } | { readonly maintenance: boolean },
  ): Promise<ApiResult<ComputeHost>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/admin/compute-hosts/{computeHostId}", {
          body,
          params: { path: { computeHostId } },
        }),
      (value) => value,
    ),
  updateTemplate: (templateId: string, isEnabled: boolean): Promise<ApiResult<AdminTemplate>> =>
    sendApiRequest(
      () =>
        client.request("patch", "/admin/templates/{templateId}", {
          body: { enabled: isEnabled },
          params: { path: { templateId } },
        }),
      (value) => value,
    ),
});
