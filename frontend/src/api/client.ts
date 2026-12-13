import createClient, { type Client } from "openapi-fetch";
import type { paths } from "./schema.gen.ts";

interface FieldError {
  readonly field: string;
  readonly code: string;
}

type ApiFailure =
  | {
      readonly kind: "problem";
      readonly status: number;
      readonly code: string;
      readonly errors: readonly FieldError[];
    }
  | { readonly kind: "network" }
  | { readonly kind: "unexpected"; readonly status: number | undefined };

type ApiResult<T> = { readonly kind: "success"; readonly data: T } | ApiFailure;

interface ApiResponse<T> {
  readonly response: Response;
  readonly data?: T;
  readonly error?: unknown;
}

const isFieldError = (value: unknown): value is FieldError =>
  typeof value === "object" &&
  value !== null &&
  "field" in value &&
  typeof value.field === "string" &&
  "code" in value &&
  typeof value.code === "string";

const fieldErrors = (error: object): readonly FieldError[] => {
  if ("errors" in error && Array.isArray(error.errors)) {
    return error.errors.filter(isFieldError).map(({ field, code }) => ({ code, field }));
  }
  return [];
};

const normalizeResponse = <T>({
  response,
  error,
  data,
}: ApiResponse<T>): ApiResult<T | undefined> => {
  if (response.ok) {
    return { data, kind: "success" };
  }
  if (
    typeof error === "object" &&
    error !== null &&
    "code" in error &&
    typeof error.code === "string"
  ) {
    return {
      code: error.code,
      errors: fieldErrors(error),
      kind: "problem",
      status: response.status,
    };
  }
  return { kind: "unexpected", status: response.status };
};

const readResponse = async <T>(
  request: () => Promise<ApiResponse<T>>,
): Promise<ApiResult<T | undefined>> => {
  try {
    return normalizeResponse(await request());
  } catch (error) {
    if (error instanceof SyntaxError) {
      return { kind: "unexpected", status: undefined };
    }
    return { kind: "network" };
  }
};

type ApiClient = Client<paths>;
const apiBasePath = "/api/v1";

const createApiClient = (origin: string): ApiClient =>
  createClient<paths>({
    baseUrl: new URL(apiBasePath, origin).href,
    credentials: "same-origin",
    fetch: (request: Request) => globalThis.fetch(request),
  });

const browserApiClient = createApiClient(globalThis.location.origin);

const sendApiRequest = async <Wire, Data>(
  request: () => Promise<ApiResponse<Wire>>,
  toData: (wire: Wire) => Data,
): Promise<ApiResult<Data>> => {
  const result = await readResponse(request);
  if (result.kind !== "success") {
    return result;
  }
  if (result.data === undefined || result.data === null) {
    return { kind: "unexpected", status: undefined };
  }
  return { data: toData(result.data), kind: "success" };
};

const sendEmptyApiRequest = async (
  request: () => Promise<ApiResponse<unknown>>,
): Promise<ApiResult<undefined>> => {
  const result = await readResponse(request);
  if (result.kind === "success") {
    return { data: undefined, kind: "success" };
  }
  return result;
};

export type { ApiClient, ApiFailure, ApiResponse, ApiResult, FieldError };

export { apiBasePath, browserApiClient, createApiClient, sendApiRequest, sendEmptyApiRequest };
