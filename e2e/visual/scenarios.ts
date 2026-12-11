// biome-ignore-all lint/security/noSecrets: 画面名・状態名の日本語の文字列で、秘密情報ではない。

import { type Json, type Overrides, sample } from "@peppesteak/openapi-mock";

type Role = "borrower" | "owner" | "anonymous";
type States = Readonly<Record<string, string>>;

const now = Date.parse("2026-12-09T03:00:00.000Z");
const msPerDay = 86_400_000;
const soonDays = 5;
const urgentDays = 0.5;
const farDays = 30;
const httpForbidden = 403;
const httpNotFound = 404;
const httpUnauthorized = 401;
// 取得の失敗は 501 で返す。500 などの 5xx は画面が待ってから再試行するため、
// 落ち着いたと判定した時点ではまだ読み込み中の表示のまま撮ってしまう。501 は再試行の対象外。
const httpNotImplemented = 501;

const personal = { displayName: "田中 太郎", id: "user-1", kind: "user", organizationAdmin: false };
const borrowersOf = new Map<"borrower" | "owner", Json[]>([
  ["borrower", [personal]],
  ["owner", []],
]);

const me = (role: "borrower" | "owner"): Overrides => ({
  getMe: {
    body: {
      borrowers: borrowersOf.get(role) ?? [],
      canCreateOrganization: true,
      displayName: "田中 太郎",
      id: "user-1",
      role,
    },
  },
});

const daysFromNow = (days: number): string => new Date(now + days * msPerDay).toISOString();

const lending = (patch: Record<string, Json>): Overrides => ({
  getBorrowerLending: { body: { ...sample("Lending"), ...patch } },
});

const forEach = (
  operationIds: readonly string[],
  build: (id: string) => Overrides[string],
): Overrides => Object.fromEntries(operationIds.map((id) => [id, build(id)]));

const emptyList = (...ids: string[]): Overrides => forEach(ids, () => ({ body: { items: [] } }));
const hanging = (...ids: string[]): Overrides => forEach(ids, () => ({ hang: true }));
const failing = (...ids: string[]): Overrides =>
  forEach(ids, () => ({
    body: { code: "internal", status: httpNotImplemented, title: "取得できません" },
    status: httpNotImplemented,
  }));

const problem = (operationId: string, status: number, code: string): Overrides => ({
  [operationId]: { body: { code, status, title: code }, status },
});

const unauthenticated: Overrides = {
  getMe: {
    body: { code: "auth.unauthenticated", status: httpUnauthorized, title: "未認証" },
    status: httpUnauthorized,
  },
};

const expectedFor = (screen: string): readonly string[] => {
  if (screen === "借り手/Web で公開") {
    return ["listEndpoints", "listPublicNames"];
  }
  return [];
};

const borrower = (
  screen: string,
  path: string,
  states: States = {},
  overrides: Overrides = {},
): Scenario => ({
  overrides: { ...me("borrower"), ...overrides },
  expectedOperations: expectedFor(screen),
  path: `borrower${path}`,
  role: "borrower",
  screen,
  states,
});

const owner = (
  screen: string,
  path: string,
  states: States = {},
  overrides: Overrides = {},
): Scenario => ({
  overrides: { ...me("owner"), ...overrides },
  path: `lender${path}`,
  role: "owner",
  screen,
  states,
});

const pendingOrganization: Overrides = {
  listOrganizations: { body: { items: [{ ...sample("Organization"), status: "pending" }] } },
};

const borrowerScenarios: readonly Scenario[] = [
  borrower(
    "借り手/ホーム",
    "",
    { lending: "active", stage: "normal" },
    lending({ expiresAt: daysFromNow(farDays), status: "active" }),
  ),
  borrower(
    "借り手/ホーム",
    "",
    { stage: "soon" },
    lending({ expiresAt: daysFromNow(soonDays), status: "active" }),
  ),
  borrower(
    "借り手/ホーム",
    "",
    { stage: "urgent" },
    lending({ expiresAt: daysFromNow(urgentDays), status: "active" }),
  ),
  borrower(
    "借り手/ホーム",
    "",
    { lending: "paused" },
    lending({ expiresAt: daysFromNow(farDays), status: "paused" }),
  ),
  borrower("借り手/はじめに", "/start"),
  borrower("借り手/VM の一覧", "/vms", { list: "normal" }),
  borrower("借り手/VM の一覧", "/vms", { list: "empty" }, emptyList("listInstances")),
  borrower("借り手/VM の一覧", "/vms", { list: "loading" }, hanging("listInstances")),
  borrower("借り手/VM の一覧", "/vms", { list: "failed" }, failing("listInstances")),
  borrower("借り手/VM の作成", "/vms/create", { lending: "active" }),
  borrower("借り手/VM の作成", "/vms/create", { lending: "paused" }, lending({ status: "paused" })),
  borrower("借り手/VM の詳細と接続案内", "/vms/instance-1", { conn: "ready" }),
  borrower("借り手/操作履歴", "/operations", { list: "normal" }),
  borrower("借り手/操作履歴", "/operations", { list: "empty" }, emptyList("listOperations")),
  borrower("借り手/操作履歴", "/operations", { list: "loading" }, hanging("listOperations")),
  borrower("借り手/操作履歴", "/operations", { list: "failed" }, failing("listOperations")),
  borrower("借り手/接続の鍵", "/keys"),
  borrower("借り手/組織", "/organizations", { org: "none" }, emptyList("listOrganizations")),
  borrower("借り手/組織", "/organizations", { org: "active" }),
  borrower("借り手/組織", "/organizations", { org: "pending" }, pendingOrganization),
  borrower("借り手/Web で公開", "/publications", { list: "normal" }),
  borrower(
    "借り手/Web で公開",
    "/publications",
    { list: "empty" },
    emptyList("listEndpoints", "listPublicNames"),
  ),
  borrower("借り手/Web で公開", "/publications", { list: "loading" }, hanging("listEndpoints")),
  borrower("借り手/Web で公開", "/publications", { list: "failed" }, failing("listEndpoints")),
  borrower("借り手/利用案内", "/guide"),
  borrower(
    "公開側/エラー画面",
    "/vms/instance-1",
    { kind: "notfound" },
    problem("getInstance", httpNotFound, "instance.not_found"),
  ),
  borrower(
    "公開側/エラー画面",
    "/vms/instance-1",
    { contact: "lender", kind: "forbidden" },
    problem("getInstance", httpForbidden, "auth.owner_required"),
  ),
];

const ownerScenarios: readonly Scenario[] = [
  owner("貸し手/ホーム", ""),
  owner("貸し手/要対応", "/actions"),
  owner("貸し手/借り手", "/borrowers", { list: "normal" }),
  owner("貸し手/借り手", "/borrowers", { list: "empty" }, emptyList("adminListLendings")),
  owner("貸し手/借り手", "/borrowers", { list: "loading" }, hanging("adminListLendings")),
  owner("貸し手/借り手", "/borrowers", { list: "failed" }, failing("adminListLendings")),
  owner("貸し手/貸出の終了", "/borrowers/lending-1/end"),
  owner("貸し手/提供ホスト", "/hosts", { list: "normal" }),
  owner("貸し手/提供ホスト", "/hosts", { list: "empty" }, emptyList("adminListComputeHosts")),
  owner("貸し手/提供ホスト", "/hosts", { list: "loading" }, hanging("adminListComputeHosts")),
  owner("貸し手/提供ホスト", "/hosts", { list: "failed" }, failing("adminListComputeHosts")),
  owner("貸し手/処理履歴", "/operations", { list: "normal" }),
  owner("貸し手/処理履歴", "/operations", { list: "empty" }, emptyList("adminListOperations")),
  owner("貸し手/処理履歴", "/operations", { list: "loading" }, hanging("adminListOperations")),
  owner("貸し手/処理履歴", "/operations", { list: "failed" }, failing("adminListOperations")),
  owner("貸し手/組織（貸し手）", "/organizations"),
  owner("貸し手/利用案内（貸し手）", "/guide"),
];

const publicScenarios: readonly Scenario[] = [
  {
    overrides: unauthenticated,
    path: "login",
    role: "anonymous",
    screen: "公開側/ログイン",
    states: { state: "normal" },
  },
  {
    overrides: {},
    path: "intro",
    role: "anonymous",
    screen: "公開側/紹介",
    states: {},
    noApi: true,
  },
];

/**
 * 1枚のスクリーンショットになる画面と状態。
 * screen は docs/architecture/screens.md の見出し（「借り手/ホーム」のように役割を前に付ける）、
 * states は同じ資料の `設定名: 値` に対応させる。資料と合わないと report.ts が指摘する。
 */
export interface Scenario {
  readonly expectedOperations?: readonly string[];
  readonly noApi?: boolean;
  readonly screen: string;
  readonly states: States;
  readonly path: string;
  readonly role: Role;
  readonly overrides: Overrides;
}

export const scenarios: readonly Scenario[] = [
  ...publicScenarios,
  ...borrowerScenarios,
  ...ownerScenarios,
];
