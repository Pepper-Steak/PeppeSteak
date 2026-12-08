import { HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import { createPublicationActionUseCases } from "../application/publication/publications.ts";
import { createApiClient } from "../infrastructure/api/client.ts";
import { createPublicationActionApi } from "../infrastructure/publication/publicationApi.ts";
import { listenConsole } from "./consoleFixtures.ts";
import { mockApiOrigin } from "./mockApi.ts";
import { pendingOperation } from "./operationFixture.ts";

const borrowerId = "test-borrower";
const apiEndpoint = `${mockApiOrigin}/api/v1/borrowers/${borrowerId}/endpoints`;
const accepted = 202;

describe("publication action API", () => {
  it("uses the same idempotency key if the prepared registration is re-sent", async () => {
    const keys: string[] = [];
    const client = createApiClient(mockApiOrigin);
    const actions = createPublicationActionUseCases(
      createPublicationActionApi(client),
      () => "test-key",
    );
    const server = listenConsole(
      http.post(apiEndpoint, ({ request }) => {
        keys.push(request.headers.get("Idempotency-Key") ?? "");
        return HttpResponse.json(
          { ...pendingOperation, kind: "create_endpoint" },
          { status: accepted },
        );
      }),
    );
    try {
      const submit = actions.prepareCreate(borrowerId, {
        instanceId: "vm",
        port: 8080,
        publicName: "demo",
      });
      expect(await submit()).toMatchObject({ data: { kind: "create_endpoint" }, kind: "success" });
      expect(await submit()).toMatchObject({ kind: "success" });
      expect(keys).toStrictEqual(["test-key", "test-key"]);
    } finally {
      server.close();
    }
  });
});
