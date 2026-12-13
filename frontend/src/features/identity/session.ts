import type {
  ConsoleRole as ApiConsoleRole,
  CurrentUser as ApiCurrentUser,
  SessionApi as ApiSessionApi,
} from "../../api/identity.ts";

export type ConsoleRole = ApiConsoleRole;

export type CurrentUser = ApiCurrentUser;

export type SessionApi = ApiSessionApi;

export interface OwnerPreference {
  readonly read: (viewerId: string) => string | undefined;
  readonly save: (viewerId: string, key: string) => void;
}

export interface LoginReturn {
  readonly read: () => string | undefined;
  readonly save: (path: string) => void;
  readonly clear: () => void;
}
