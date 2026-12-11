import type { MockResponse, Overrides, Tally } from "@peppesteak/openapi-mock";
import { mockResponseFor, operationIdFor } from "@peppesteak/openapi-mock";
import type { Page, Route } from "@playwright/test";

const apiPrefix = "/api/v1";

const fulfillResponse = (route: Route, response: MockResponse): Promise<void> =>
  route.fulfill({ ...response, headers: { ...response.headers } });

type ResponseResult =
  | { readonly kind: "answered"; readonly operationId: string }
  | { readonly kind: "pending"; readonly operationId: string }
  | { readonly kind: "unmatched" };

const respond = async (
  route: Route,
  method: string,
  path: string,
  overrides: Overrides,
): Promise<ResponseResult> => {
  const operationId = operationIdFor(method, path);
  if (operationId === undefined) {
    await fulfillResponse(route, mockResponseFor(method, path));
    return { kind: "unmatched" };
  }

  if (overrides[operationId]?.hang === true) {
    return { kind: "pending", operationId };
  }

  await fulfillResponse(route, mockResponseFor(method, path, overrides));
  return { kind: "answered", operationId };
};

const recordResult = (result: ResponseResult, method: string, path: string, tally: Tally): void => {
  if (result.kind === "unmatched") {
    tally.unmatched.push(`${method} ${path}`);
    return;
  }
  tally.used.add(result.operationId);
  if (result.kind === "pending") {
    tally.pending += 1;
    return;
  }
  tally.answered += 1;
};

const handleRoute = async (route: Route, overrides: Overrides, tally: Tally): Promise<void> => {
  const request = route.request();
  const method = request.method();
  const path = new URL(request.url()).pathname.slice(apiPrefix.length);
  recordResult(await respond(route, method, path, overrides), method, path, tally);
};

/** /api/v1 への要求を OpenAPI 契約に沿った応答で返す。 */
export const mockApi = async (page: Page, overrides: Overrides): Promise<Tally> => {
  const tally: Tally = { answered: 0, pending: 0, unmatched: [], used: new Set() };
  await page.route(`**${apiPrefix}/**`, (route) => handleRoute(route, overrides, tally));
  return tally;
};
