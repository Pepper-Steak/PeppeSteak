import createClient, { type Client } from "openapi-fetch";
import type { ApiResult, FieldError } from "../../application/api/ApiResult.ts";
import type { paths } from "./schema.gen.ts";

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

export type ApiClient = Client<paths>;
export const apiBasePath = "/api/v1";

export const createApiClient = (origin: string): ApiClient =>
  createClient<paths>({
    baseUrl: new URL(apiBasePath, origin).href,
    credentials: "same-origin",
  });

export const sendApiRequest = async <Wire, Data>(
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

export const sendEmptyApiRequest = async (
  request: () => Promise<ApiResponse<unknown>>,
): Promise<ApiResult<undefined>> => {
  const result = await readResponse(request);
  if (result.kind === "success") {
    return { data: undefined, kind: "success" };
  }
  return result;
};
