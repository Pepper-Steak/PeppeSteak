import type { ApiResult } from "../../application/api/ApiResult.ts";
import type { RegisterSshKey, SshKey, SshKeyPort } from "../../application/identity/sshKeys.ts";
import { type ApiClient, sendApiRequest, sendEmptyApiRequest } from "../api/client.ts";
import type { components } from "../api/schema.gen.ts";

const toSshKey = ({
  id,
  name,
  fingerprint,
  createdAt,
}: components["schemas"]["SSHKey"]): SshKey => ({
  createdAt,
  fingerprint,
  id,
  name,
});

export const createSshKeyApi = (client: ApiClient): SshKeyPort => ({
  list: (): Promise<ApiResult<readonly SshKey[]>> =>
    sendApiRequest(
      () => client.request("get", "/ssh-keys"),
      ({ items }) => items.map(toSshKey),
    ),
  register: ({ name, publicKey }: RegisterSshKey): Promise<ApiResult<SshKey>> =>
    sendApiRequest(
      () => client.request("post", "/ssh-keys", { body: { name, publicKey } }),
      toSshKey,
    ),
  remove: (sshKeyId: string): Promise<ApiResult<undefined>> =>
    sendEmptyApiRequest(() =>
      client.request("delete", "/ssh-keys/{sshKeyId}", { params: { path: { sshKeyId } } }),
    ),
});
