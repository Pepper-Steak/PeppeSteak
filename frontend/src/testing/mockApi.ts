import { type HttpHandler, HttpResponse, http } from "msw/http";
import { apiBasePath } from "../infrastructure/api/client.ts";
import type { paths } from "../infrastructure/api/schema.gen.ts";

type Method = "get" | "post" | "put" | "patch" | "delete";
type ApiPath<M extends Method> = {
  [P in keyof paths]: paths[P][M] extends { responses: object } ? P : never;
}[keyof paths];

type Responses<M extends Method, P extends ApiPath<M>> = paths[P][M] extends { responses: infer R }
  ? R
  : never;

type JsonBody<R> = R extends { content: { "application/json": infer B } }
  ? B
  : R extends { content: { "application/problem+json": infer B } }
    ? B
    : never;

const pathParameter = /\{(?<name>[^}]+)\}/gu;

export const mockApiOrigin = "http://localhost:3000";

export const mockApiJson = <
  M extends Method,
  P extends ApiPath<M>,
  S extends keyof Responses<M, P> & number,
>(
  method: M,
  path: P,
  status: S,
  response: {
    readonly body: NoInfer<JsonBody<Responses<M, P>[S]>>;
    readonly inspect?: (request: Request) => void;
  },
): HttpHandler =>
  http[method](mockApiOrigin + apiBasePath + path.replace(pathParameter, ":$1"), ({ request }) => {
    response.inspect?.(request);
    const headers = new Headers();
    const firstErrorStatus = 400;
    if (status >= firstErrorStatus) {
      headers.set("Content-Type", "application/problem+json");
    }
    headers.set("Content-Type", headers.get("Content-Type") ?? "application/json");
    return new HttpResponse(JSON.stringify(response.body), { headers, status });
  });
