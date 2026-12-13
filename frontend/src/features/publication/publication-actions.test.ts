import { HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import { publicationActionApi } from "../../api/publication.ts";
import { listenConsole } from "../../testing/consoleFixtures.ts";
import { mockApiOrigin } from "../../testing/mockApi.ts";
import { pendingOperation } from "../../testing/operationFixture.ts";
import { createPublicationActionUseCases } from "./publications.ts";

const borrowerId = "test-borrower";
const apiEndpoint = `${mockApiOrigin}/api/v1/borrowers/${borrowerId}/endpoints`;
const accepted = 202;

describe("publication action API", () => {
  it("uses the same idempotency key if the prepared registration is re-sent", async () => {
    const keys: string[] = [];
    const actions = createPublicationActionUseCases(publicationActionApi, () => "test-key");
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
