import type { ApiResult } from "../api/ApiResult.ts";

export interface SshKey {
  readonly id: string;
  readonly name: string;
  readonly fingerprint: string;
  readonly createdAt: string;
}

export interface RegisterSshKey {
  readonly name: string;
  readonly publicKey: string;
}

export interface SshKeyPort {
  readonly list: () => Promise<ApiResult<readonly SshKey[]>>;
  readonly register: (input: RegisterSshKey) => Promise<ApiResult<SshKey>>;
  readonly remove: (id: string) => Promise<ApiResult<undefined>>;
}

/** Browser file handle shape kept independent from the DOM File type. */
export interface SshPublicKeyFile {
  readonly name: string;
}

export interface SshKeyFileReaderPort {
  readonly read: (file: SshPublicKeyFile) => Promise<string>;
}

export const createSshKeyUseCases = (port: SshKeyPort): SshKeyPort => ({
  list: (): Promise<ApiResult<readonly SshKey[]>> => port.list(),
  register: (input: RegisterSshKey): Promise<ApiResult<SshKey>> => port.register(input),
  remove: (id: string): Promise<ApiResult<undefined>> => port.remove(id),
});
