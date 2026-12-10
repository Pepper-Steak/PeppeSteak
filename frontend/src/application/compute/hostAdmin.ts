import type { ApiResult } from "../api/ApiResult.ts";

export interface HostResources {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}
export interface ComputeHost {
  readonly id: string;
  readonly name: string;
  readonly status: "online" | "maintenance" | "unreachable";
  readonly capacity: HostResources;
  readonly allocated: HostResources;
  readonly storageUsagePercent?: number | null | undefined;
  readonly datacenterFirewallEnabled?: boolean | null | undefined;
  readonly observedAt: string | null;
}
export interface TemplateSource {
  readonly computeHostId: string;
  readonly vmid: number;
}
export interface AdminTemplate {
  readonly id: string;
  readonly name: string;
  readonly enabled: boolean;
  readonly sources: readonly TemplateSource[];
}
export interface HostAdmin {
  readonly listHosts: () => Promise<ApiResult<readonly ComputeHost[]>>;
  readonly updateHost: (
    id: string,
    change: { readonly capacity: HostResources } | { readonly maintenance: boolean },
  ) => Promise<ApiResult<ComputeHost>>;
  readonly listTemplates: () => Promise<ApiResult<readonly AdminTemplate[]>>;
  readonly registerTemplate: (
    name: string,
    sources: readonly TemplateSource[],
  ) => Promise<ApiResult<AdminTemplate>>;
  readonly updateTemplate: (id: string, enabled: boolean) => Promise<ApiResult<AdminTemplate>>;
}
