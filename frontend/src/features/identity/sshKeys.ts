import type {
  RegisterSshKey as ApiRegisterSshKey,
  SshKey as ApiSshKey,
  SshKeyPort as ApiSshKeyPort,
} from "../../api/identity.ts";

export type SshKey = ApiSshKey;

export type RegisterSshKey = ApiRegisterSshKey;

export type SshKeyPort = ApiSshKeyPort;

/** Browser file handle shape kept independent from the DOM File type. */
export interface SshPublicKeyFile {
  readonly name: string;
}

export interface SshKeyFileReaderPort {
  readonly read: (file: SshPublicKeyFile) => Promise<string>;
}
