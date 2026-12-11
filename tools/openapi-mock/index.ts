// biome-ignore lint/correctness/noNodejsModules: この共有処理は Node.js の E2E と Vite 開発サーバーで契約 YAML を読む。
import { readFile } from "node:fs/promises";
// biome-ignore lint/correctness/noNodejsModules: この共有処理は Node.js の E2E と Vite 開発サーバーで契約 YAML を読む。
import { fileURLToPath } from "node:url";
import { parse } from "yaml";

interface Entry {
  readonly method: string;
  readonly pattern: RegExp;
  readonly operationId: string;
  readonly status: number;
  readonly schema: unknown;
}

const specPath = fileURLToPath(new URL("../../api/openapi.yaml", import.meta.url));
const document: unknown = parse(await readFile(specPath, "utf8"));
const refPrefix = "#/components/schemas/";
const maxDepth = 6;
const placeholder = "サンプル";
const pathParameter = /\{[^}]+\}/gu;
const methods = ["get", "post", "put", "patch", "delete"];
const formats = new Map<string, string>([
  ["date-time", "2026-12-09T03:00:00.000Z"],
  ["uuid", "00000000-0000-4000-8000-000000000001"],
]);
const httpOk = 200;
const httpNotFound = 404;
const httpNoContent = 204;
const httpAccepted = 202;

const isRecord = (value: unknown): value is Record<string, unknown> =>
  value instanceof Object && !Array.isArray(value);

/** 契約のうち、読み取る項目だけを名前で持つ。 */
interface Node {
  readonly $ref?: unknown;
  readonly allOf?: unknown;
  readonly anyOf?: unknown;
  readonly components?: unknown;
  readonly content?: unknown;
  readonly default?: unknown;
  readonly enum?: unknown;
  readonly example?: unknown;
  readonly format?: unknown;
  readonly items?: unknown;
  readonly oneOf?: unknown;
  readonly operationId?: unknown;
  readonly paths?: unknown;
  readonly properties?: unknown;
  readonly required?: unknown;
  readonly responses?: unknown;
  readonly schema?: unknown;
  readonly schemas?: unknown;
  readonly type?: unknown;
}

const record = (value: unknown): Record<string, unknown> => {
  if (isRecord(value)) {
    return value;
  }
  return {};
};

const node = (value: unknown): Node => {
  if (isRecord(value)) {
    return value;
  }
  return {};
};

const list = (value: unknown): unknown[] => {
  if (Array.isArray(value)) {
    return value;
  }
  return [];
};

const specRoot = node(document);
const schemas = record(node(specRoot.components).schemas);
const sharedResponses = record(node(specRoot.components).responses);
const responseRefPrefix = "#/components/responses/";

/** 外から来た値を、JSON として確かめながら取り出す。 */
const toJson = (value: unknown): Json | undefined => {
  if (typeof value === "string" || typeof value === "number" || typeof value === "boolean") {
    return value;
  }
  if (value === null) {
    // biome-ignore lint/nursery/noNull: JSON の null を OpenAPI の nullable 応答に使う。
    return null;
  }
  if (Array.isArray(value)) {
    return value.flatMap((item) => toJson(item) ?? []);
  }
  if (isRecord(value)) {
    return Object.fromEntries(
      Object.entries(value).flatMap(([key, item]) => {
        const json = toJson(item);
        if (json === undefined) {
          return [];
        }
        return [[key, json]];
      }),
    );
  }
  return undefined;
};

const resolve = (input: unknown): Node => {
  const schema = node(input);
  const ref = schema.$ref;
  if (typeof ref !== "string") {
    return schema;
  }
  return resolve(schemas[ref.replace(refPrefix, "")]);
};

const scalar = (schema: Node): Json => {
  const [first] = list(schema.enum);
  const literal = toJson(first);
  if (literal !== undefined) {
    return literal;
  }
  if (schema.type === "integer" || schema.type === "number") {
    return 1;
  }
  if (schema.type === "boolean") {
    return false;
  }
  return formats.get(String(schema.format)) ?? placeholder;
};

const composite = (schema: Node, depth: number): Json | undefined => {
  if (schema.allOf !== undefined) {
    return Object.assign({}, ...list(schema.allOf).map((part) => synthesize(part, depth + 1)));
  }
  const [firstVariant] = list(schema.oneOf ?? schema.anyOf);
  if (firstVariant !== undefined) {
    return synthesize(firstVariant, depth + 1);
  }
  if (schema.type === "array") {
    return arrayOf(schema, depth);
  }
  if (schema.type === "object" || schema.properties !== undefined) {
    return objectOf(schema, depth);
  }
  return undefined;
};

const synthesize = (input: unknown, depth = 0): Json => {
  const schema = resolve(input);
  return toJson(schema.example ?? schema.default) ?? composite(schema, depth) ?? scalar(schema);
};

const arrayOf = (schema: Node, depth: number): Json[] => {
  if (depth >= maxDepth || schema.items === undefined) {
    return [];
  }
  return [synthesize(schema.items, depth + 1)];
};

const objectOf = (schema: Node, depth: number): Record<string, Json> => {
  const required = list(schema.required);
  const properties = record(schema.properties);
  const kept = Object.keys(properties).filter((key) => depth < maxDepth || required.includes(key));
  return Object.fromEntries(kept.map((key) => [key, synthesize(properties[key], depth + 1)]));
};

const responseNode = (value: unknown): Node => {
  const response = node(value);
  if (typeof response.$ref === "string" && response.$ref.startsWith(responseRefPrefix)) {
    return node(sharedResponses[response.$ref.slice(responseRefPrefix.length)]);
  }
  return response;
};

const entryOf = (path: string, method: string, operation: Node): Entry => {
  const responses = record(operation.responses);
  const code = Object.keys(responses).find((key) => key.startsWith("2")) ?? String(httpOk);
  const content = record(responseNode(responses[code]).content);
  return {
    method: method.toUpperCase(),
    operationId: String(operation.operationId),
    pattern: new RegExp(`^${path.replace(pathParameter, "[^/]+")}$`, "u"),
    schema: node(content["application/json"]).schema,
    status: Number(code),
  };
};

const entries: Entry[] = Object.entries(record(specRoot.paths)).flatMap(([path, item]) =>
  methods
    .filter((method) => isRecord(record(item)[method]))
    .map((method) => entryOf(path, method, node(record(item)[method]))),
);

const bodyText = (entry: Entry, override: Override | undefined, status: number): string => {
  if (status === httpNoContent) {
    return "";
  }
  if (override?.body !== undefined) {
    return JSON.stringify(override.body);
  }
  if (entry.schema === undefined) {
    return "";
  }
  return JSON.stringify(synthesize(entry.schema));
};

const responseHeaders = (body: string, status: number): Record<string, string> => {
  if (status !== httpAccepted || body.length === 0) {
    return {};
  }
  const value: unknown = JSON.parse(body);
  if (!isRecord(value)) {
    return {};
  }
  const id: unknown = Reflect.get(value, "id");
  if (typeof id !== "string") {
    return {};
  }
  return { location: `/api/v1/operations/${encodeURIComponent(id)}` };
};

const responseOf = (entry: Entry, override: Override | undefined): MockResponse => {
  const status = override?.status ?? entry.status;
  const body = bodyText(entry, override, status);
  return {
    body,
    contentType: "application/json",
    headers: responseHeaders(body, status),
    status,
  };
};

type Json = null | boolean | number | string | Json[] | JsonObject;
interface JsonObject extends Record<string, Json> {}

/** 応答を差し替える。status を省くと契約の成功応答、body を省くとスキーマから作った応答にする。 */
interface Override {
  readonly status?: number;
  readonly body?: Json;
  /** 応答を返さず、読み込み中の表示を撮る。 */
  readonly hang?: boolean;
}
type Overrides = Readonly<Record<string, Override>>;

interface MockResponse {
  readonly body: string;
  readonly contentType: string;
  readonly headers: Readonly<Record<string, string>>;
  readonly status: number;
}

interface Tally {
  /** 契約に無い要求。画面が使った API の抜けを示す。 */
  readonly unmatched: string[];
  readonly used: Set<string>;
  answered: number;
  pending: number;
}

/** 名前付きスキーマから作った例。状態に合わせて一部だけ書き換えるときの土台にする。 */
const sample = (name: string): Record<string, Json> => {
  const value = synthesize({ $ref: `${refPrefix}${name}` });
  if (value !== null && typeof value === "object" && !Array.isArray(value)) {
    return value;
  }
  throw new Error(`schema ${name} is not an object`);
};

const entryFor = (method: string, path: string): Entry | undefined =>
  entries.find((item) => item.method === method.toUpperCase() && item.pattern.test(path));

const operationIdFor = (method: string, path: string): string | undefined =>
  entryFor(method, path)?.operationId;

/** OpenAPI 契約に沿った応答。override は operationId ごとに状態を差し替える。 */
const mockResponseFor = (method: string, path: string, overrides: Overrides = {}): MockResponse => {
  const entry = entryFor(method, path);
  if (entry === undefined) {
    return { body: "{}", contentType: "application/json", headers: {}, status: httpNotFound };
  }
  return responseOf(entry, overrides[entry.operationId]);
};

export type { Json, JsonObject, MockResponse, Override, Overrides, Tally };
export { mockResponseFor, operationIdFor, sample };
