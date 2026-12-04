import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { CurrentUser, SessionApi } from "../../application/identity/session.ts";
import { type ApiClient, sendApiRequest, sendEmptyApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

const toCurrentUser = ({
  id,
  displayName,
  role,
  canCreateOrganization,
  borrowers,
}: components["schemas"]["Me"]): CurrentUser => ({
  borrowers: borrowers.map(({ id: borrowerId, displayName: name, kind, organizationAdmin }) => ({
    displayName: name,
    id: borrowerId,
    kind,
    organizationAdmin,
  })),
  canCreateOrganization,
  displayName,
  id,
  role,
});

export const createSessionApi = (client: ApiClient): SessionApi => ({
  getMe: (): Promise<ApiResult<CurrentUser>> =>
    sendApiRequest(() => client.request("get", "/me"), toCurrentUser),
  logout: (): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() => client.request("post", "/auth/logout")),
});
