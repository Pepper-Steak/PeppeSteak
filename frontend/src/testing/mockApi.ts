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

type Digit = 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9;
type ToNumber<S extends string> = S extends `${infer N extends number}` ? N : never;
type ErrorStatus = ToNumber<`${4 | 5}${Digit}${Digit}`>;
type ApiStatus<R> = (keyof R & number) | ("default" extends keyof R ? ErrorStatus : never);

type ResponseFor<R, S> = S extends keyof R
  ? R[S]
  : R extends { default: infer Default }
    ? Default
    : never;

type JsonBody<R> = R extends { content: { "application/json": infer B } }
  ? B
  : R extends { content: { "application/problem+json": infer B } }
    ? B
    : never;

const pathParameter = /\{(?<name>[^}]+)\}/gu;
const firstErrorStatus = 400;

const matchApiPath = (path: keyof paths): string =>
  mockApiOrigin + apiBasePath + path.replace(pathParameter, ":$1");

const contentType = (status: number): "application/problem+json" | "application/json" => {
  if (status >= firstErrorStatus) {
    return "application/problem+json";
  }
  return "application/json";
};

export const mockApiOrigin = "http://localhost:3000";

export const mockApiJson = <
  M extends Method,
  P extends ApiPath<M>,
  S extends ApiStatus<Responses<M, P>>,
>(
  method: M,
  path: P,
  status: S,
  response: {
    readonly body: NoInfer<JsonBody<ResponseFor<Responses<M, P>, S>>>;
    readonly inspect?: (request: Request) => void;
  },
): HttpHandler =>
  http[method](matchApiPath(path), ({ request }) => {
    response.inspect?.(request);
    return new HttpResponse(JSON.stringify(response.body), {
      headers: { "Content-Type": contentType(status) },
      status,
    });
  });

export const mockApiNetworkError = <M extends Method>(method: M, path: ApiPath<M>): HttpHandler =>
  http[method](matchApiPath(path), () => HttpResponse.error());
