import type { ConsoleRole } from "../features/identity/session.ts";
import { roleHome } from "./layouts/consoleMenu.ts";

const consoleOrigin = "https://console.invalid";

export const safeConsoleReturn = (value: unknown): string | undefined => {
  if (typeof value !== "string" || !value.startsWith("/")) {
    return undefined;
  }
  const url = URL.parse(value, consoleOrigin);
  if (url?.origin !== consoleOrigin) {
    return undefined;
  }
  const { pathname, search, hash } = url;
  const isKnownArea = Object.values(roleHome).some(
    (home) => pathname === home || pathname.startsWith(`${home}/`),
  );
  if (pathname === "/" || isKnownArea) {
    return `${pathname}${search}${hash}`;
  }
  return undefined;
};

export const resumeConsole = (role: ConsoleRole, saved: string | undefined): string => {
  const home = roleHome[role];
  const target = safeConsoleReturn(saved);
  if (
    target !== undefined &&
    (target === home ||
      target.startsWith(`${home}/`) ||
      target.startsWith(`${home}?`) ||
      target.startsWith(`${home}#`))
  ) {
    return target;
  }
  return home;
};
