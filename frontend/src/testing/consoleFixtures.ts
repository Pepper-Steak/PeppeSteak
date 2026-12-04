import type { HttpHandler } from "msw/http";
import { setupServer } from "msw/node";
import type { components } from "../infrastructure/api/schema.gen.ts";
import { mockApiJson } from "./mockApi.ts";

type Me = components["schemas"]["Me"];

export const ok = 200;
export const personal = {
  displayName: "Alice",
  id: "alice",
  kind: "user",
  organizationAdmin: false,
} as const;
export const organization = {
  displayName: "Lab",
  id: "lab",
  kind: "organization",
  organizationAdmin: true,
} as const;

export const mockMe = (
  role: Me["role"] = "borrower",
  borrowers: Me["borrowers"] = [personal],
): HttpHandler =>
  mockApiJson("get", "/me", ok, {
    body: {
      borrowers,
      canCreateOrganization: false,
      displayName: personal.displayName,
      id: personal.id,
      role,
    },
  });

export const mockSshKeys = (): HttpHandler =>
  mockApiJson("get", "/ssh-keys", ok, { body: { items: [] } });

export const listenConsole = (...handlers: HttpHandler[]): ReturnType<typeof setupServer> => {
  const server = setupServer(...handlers);
  server.listen({ onUnhandledFrame: "error" });
  return server;
};
