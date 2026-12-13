import type { LoginReturn, OwnerPreference } from "../../features/identity/session.ts";
import { readStoredValue, storeValue } from "../../lib/browserStorage.ts";

const returnKey = "peppesteak:login-return";
const ownerKey = (viewerId: string): string => `peppesteak:owner:${viewerId}`;

export const browserOwnerPreference: OwnerPreference = {
  read: (viewerId: string): string | undefined =>
    readStoredValue("localStorage", ownerKey(viewerId)),
  save: (viewerId: string, key: string): void => {
    storeValue("localStorage", ownerKey(viewerId), key);
  },
};

export const browserLoginReturn: LoginReturn = {
  clear: (): void => {
    storeValue("sessionStorage", returnKey);
  },
  read: (): string | undefined => readStoredValue("sessionStorage", returnKey),
  save: (path: string): void => {
    storeValue("sessionStorage", returnKey, path);
  },
};
