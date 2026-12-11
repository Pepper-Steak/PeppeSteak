import { entries, type Overrides, responseOf } from "./openapi-mock.ts";
import type { MockResponse } from "./openapi-mock-response-types.ts";

const httpNotFound = 404;

/** Vite の手動確認モードからも使う、OpenAPI 契約に沿った応答。 */
export const mockResponseFor = (
  method: string,
  path: string,
  overrides: Overrides = {},
): MockResponse => {
  const entry = entries.find(
    (item) => item.method === method.toUpperCase() && item.pattern.test(path),
  );
  if (entry === undefined) {
    return { body: "{}", contentType: "application/json", headers: {}, status: httpNotFound };
  }
  return responseOf(entry, overrides[entry.operationId]);
};
