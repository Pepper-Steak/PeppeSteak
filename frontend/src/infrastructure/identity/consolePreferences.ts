import type { LoginReturn, OwnerPreference } from "../../application/identity/session.ts";

type StorageArea = "localStorage" | "sessionStorage";

const returnKey = "peppesteak:login-return";
const ownerKey = (viewerId: string): string => `peppesteak:owner:${viewerId}`;

const read = (area: StorageArea, key: string): string | undefined => {
  try {
    return globalThis[area].getItem(key) ?? undefined;
  } catch {
    return undefined;
  }
};

const write = (area: StorageArea, key: string, value: string | undefined): void => {
  try {
    if (value === undefined) {
      globalThis[area].removeItem(key);
      return;
    }
    globalThis[area].setItem(key, value);
  } catch {
    // 保存を禁止したブラウザでも、開いている画面では操作を続けられる。
  }
};

export const browserOwnerPreference: OwnerPreference = {
  read: (viewerId: string): string | undefined => read("localStorage", ownerKey(viewerId)),
  save: (viewerId: string, key: string): void => write("localStorage", ownerKey(viewerId), key),
};

export const browserLoginReturn: LoginReturn = {
  clear: (): void => write("sessionStorage", returnKey, undefined),
  read: (): string | undefined => read("sessionStorage", returnKey),
  save: (path: string): void => write("sessionStorage", returnKey, path),
};
