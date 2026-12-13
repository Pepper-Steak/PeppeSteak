import type {
  AdminTemplate as ApiAdminTemplate,
  ComputeHost as ApiComputeHost,
  HostAdmin as ApiHostAdmin,
  HostResources as ApiHostResources,
  TemplateSource as ApiTemplateSource,
} from "../../api/compute.ts";

export type HostResources = ApiHostResources;
export type ComputeHost = ApiComputeHost;
export type TemplateSource = ApiTemplateSource;
export type AdminTemplate = ApiAdminTemplate;
export type HostAdmin = ApiHostAdmin;
