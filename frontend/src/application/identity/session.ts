import { type BorrowerOwner, ownerChoices } from "../../domain/identity/owner.ts";
import type { ApiResult } from "../api/ApiResult.ts";

export type ConsoleRole = "owner" | "borrower";

export interface CurrentUser {
  readonly id: string;
  readonly displayName: string;
  readonly role: ConsoleRole;
  readonly canCreateOrganization: boolean;
  readonly borrowers: readonly BorrowerOwner[];
}

export interface SessionApi {
  readonly getMe: () => Promise<ApiResult<CurrentUser>>;
  readonly logout: () => Promise<ApiResult<undefined>>;
}

export interface OwnerPreference {
  readonly read: (viewerId: string) => string | undefined;
  readonly save: (viewerId: string, key: string) => void;
}

export interface LoginReturn {
  readonly read: () => string | undefined;
  readonly save: (path: string) => void;
  readonly clear: () => void;
}

export const createSessionUseCases = (api: SessionApi): SessionApi => ({
  getMe: async (): Promise<ApiResult<CurrentUser>> => {
    const result = await api.getMe();
    if (result.kind !== "success") {
      return result;
    }
    const user = result.data;
    return { data: { ...user, borrowers: ownerChoices(user.id, user.borrowers) }, kind: "success" };
  },
  logout: api.logout,
});
