import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type {
  Organization,
  OrganizationMember,
} from "../../../application/identity/organizations.ts";
import { OrganizationPresentational } from "./OrganizationPresentational.tsx";
import type {
  ApplicationFormProps,
  GitHubTool,
  InviteTool,
  IssuedLink,
  MemberManagement,
  MemberRow,
  OrganizationView,
} from "./organizationTypes.ts";

const now = new Date("2026-12-08T03:00:00Z");
const issuedUrl = "http://localhost/console/invitations/accept#token=abc";

const lab: Organization = {
  applicantId: "alice",
  createdAt: "2026-12-01T00:00:00Z",
  githubOrg: undefined,
  googleAccounts: { domain: "lab.example.ac.jp", mode: "workspace" },
  id: "org_lab",
  kind: "invitation",
  memberCount: 3,
  name: "ml-lab",
  purpose: "研究室で機械学習の実験",
  status: "approved",
  workspaceMembersCanCreateOrganizations: false,
};

const member = (
  userId: string,
  route: OrganizationMember["memberships"][number]["route"],
  isAdmin: boolean,
): OrganizationMember => ({
  active: true,
  displayName: userId,
  memberships: [{ active: true, route, verifiedAt: undefined }],
  organizationAdmin: isAdmin,
  organizationAdminAssigned: isAdmin,
  userId,
});

const aliceRow: MemberRow = {
  admin: "dismiss",
  member: member("alice", "invitation", true),
  removal: "remove",
  self: true,
};
const bobRow: MemberRow = {
  admin: "appoint",
  member: member("bob", "invitation", false),
  removal: "remove",
  self: false,
};
const tanakaRow: MemberRow = {
  admin: "appoint",
  member: member("tanaka", "workspace_domain", false),
  removal: "exclude",
  self: false,
};
const rows: readonly MemberRow[] = [aliceRow, bobRow, tanakaRow];

const form = (overrides: Partial<ApplicationFormProps> = {}): ApplicationFormProps => ({
  draft: { draft: "none" },
  errors: {},
  onChange: vi.fn(),
  onSubmit: vi.fn(),
  submitError: undefined,
  submitting: false,
  values: { domain: "", googleMode: "invited_only", name: "", purpose: "" },
  ...overrides,
});

const management = (overrides: Partial<MemberManagement> = {}): MemberManagement => ({
  actions: { busyUserId: undefined, onRemove: vi.fn(), onToggleAdmin: vi.fn() },
  confirming: undefined,
  error: undefined,
  onCancelRemove: vi.fn(),
  onConfirmRemove: vi.fn(),
  removing: false,
  ...overrides,
});

const invite = (issued: IssuedLink | undefined): InviteTool => ({
  displayName: "",
  error: undefined,
  issued,
  issuing: false,
  onDisplayNameChange: vi.fn(),
  onIssue: vi.fn(),
});

const github: GitHubTool = {
  added: undefined,
  adding: false,
  error: undefined,
  found: undefined,
  looking: false,
  onAdd: vi.fn(),
  onLookup: vi.fn(),
  onUsernameChange: vi.fn(),
  username: "",
};

const adminView = (
  managed: MemberManagement = management(),
  tool: InviteTool = invite(undefined),
  githubTool: GitHubTool = github,
): OrganizationView => ({
  github: githubTool,
  invite: tool,
  management: managed,
  members: { rows, status: "ready" },
  org: "active",
  organization: lab,
  role: "admin",
});

const noneView = (props: ApplicationFormProps, canApply = true): OrganizationView => ({
  canApply,
  form: props,
  hasOrganizations: !canApply,
  org: "none",
});

const renderView = (view: OrganizationView): void => {
  render(<OrganizationPresentational now={now} ownerLabel="ml-lab（組織）" view={view} />);
};

const firstElement = (elements: readonly HTMLElement[]): HTMLElement => {
  const [element] = elements;
  if (element === undefined) {
    throw new Error("要素が見つかりません。");
  }
  return element;
};

describe("組織の画面の申請（org: none）", () => {
  it("申請のフォームを出し、送信できる", () => {
    const onSubmit = vi.fn();
    renderView(noneView(form({ onSubmit })));

    expect(screen.getByLabelText("組織の名前")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "組織を申請" }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it("ドメインの欄は Workspace 全体を選んだときだけ出し、入力の問題を欄に出す", () => {
    const values = { domain: "", googleMode: "workspace", name: "Lab", purpose: "研究" } as const;
    const errors = { domain: "Workspace のドメインを入力してください。" };
    renderView(noneView(form({ errors, values })));

    expect(screen.getByLabelText("Workspace のドメイン")).toBeDefined();
    expect(screen.getByText("Workspace のドメインを入力してください。")).toBeDefined();
  });

  it("申請できない立場では、フォームの代わりに理由を出す", () => {
    renderView(noneView(form(), false));

    expect(screen.queryByLabelText("組織の名前")).toBeNull();
    expect(screen.getByText("組織を申請できません")).toBeDefined();
    expect(screen.getByText("組織に所属しています")).toBeDefined();
    expect(
      screen.getByText(
        // biome-ignore lint/security/noSecrets: UI copy is asserted here, not a credential.
        "組織を申請できるのは、招待で登録した人です。GitHub の Org から入った人は申請できず、「Workspace 全体」から入った人は組織の設定によります。",
      ),
    ).toBeDefined();
  });
});

describe("組織の申請の下書き（draft）", () => {
  it("leaving では、入力を続けるか、下書きを残すか捨てて移動するかを選ばせる", () => {
    const handlers = { onDiscard: vi.fn(), onLeave: vi.fn(), onStay: vi.fn() };
    renderView(noneView(form({ draft: { draft: "leaving", ...handlers } })));

    for (const name of ["入力を続ける", "下書きを残して移動", "下書きを捨てて移動"]) {
      fireEvent.click(screen.getByRole("button", { name }));
    }
    expect(Object.values(handlers).map((fn) => fn.mock.calls.length)).toStrictEqual([1, 1, 1]);
  });

  it("restored では、戻した下書きの時刻と消す操作を出す", () => {
    const onClear = vi.fn();
    const savedAt = new Date("2026-12-08T02:50:00Z");
    renderView(noneView(form({ draft: { draft: "restored", onClear, savedAt } })));

    expect(screen.getByText("前回の下書きを戻しました")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "下書きを消す" }));
    expect(onClear).toHaveBeenCalledTimes(1);
  });
});

describe("組織の申請中（org: pending）", () => {
  it("承認待ちと、取り下げの確認を出す", () => {
    const onConfirm = vi.fn();
    const withdrawal = {
      busy: false,
      confirming: true,
      error: undefined,
      onCancel: vi.fn(),
      onConfirm,
      onWithdraw: vi.fn(),
    };
    renderView({ org: "pending", organization: { ...lab, status: "pending" }, withdrawal });

    expect(screen.getByText("ml-lab の申請は、貸し手の承認待ちです")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "取り下げる" }));
    expect(onConfirm).toHaveBeenCalledTimes(1);
  });
});

describe("組織の管理者の画面（role: admin）", () => {
  it("メンバーを加える操作と、行ごとの操作を出す", () => {
    const managed = management();
    renderView(adminView(managed));

    expect(screen.getByLabelText("招待する人の名前")).toBeDefined();
    expect(screen.getByLabelText("GitHub のユーザー名")).toBeDefined();
    const table = screen.getByRole("table", { name: "メンバー" });
    expect(within(table).getByText("alice（あなた）")).toBeDefined();
    fireEvent.click(firstElement(within(table).getAllByRole("button", { name: "管理者に指名" })));
    expect(managed.actions.onToggleAdmin).toHaveBeenCalledWith(bobRow);
  });

  it("ユーザー名から相手を確かめて組織に加える", () => {
    const onAdd = vi.fn();
    const githubTool = {
      ...github,
      found: {
        avatarUrl: "https://avatars.githubusercontent.com/u/583231",
        id: "583231",
        login: "octocat",
        name: "Octocat",
      },
      onAdd,
    };
    renderView(adminView(management(), invite(undefined), githubTool));

    expect(screen.getByRole("img", { name: "@octocat のアバター" }).getAttribute("src")).toBe(
      githubTool.found.avatarUrl,
    );
    fireEvent.click(screen.getByRole("button", { name: "組織に加える" }));
    expect(onAdd).toHaveBeenCalledTimes(1);
    expect(screen.getByRole("button", { name: "相手を確かめる" })).toBeDefined();
  });

  it("除外は名前を入力するまで確定できない", () => {
    renderView(adminView(management({ confirming: tanakaRow })));

    expect(screen.getByText("tanaka を ml-lab から除外します")).toBeDefined();
    expect(screen.getByRole("button", { name: "除外する" })).toHaveProperty("disabled", true);
  });

  it("発行した招待リンクと期限を出す", () => {
    const expiresAt = new Date("2026-12-11T03:00:00Z");
    renderView(
      adminView(management(), invite({ displayName: "Carol", expiresAt, url: issuedUrl })),
    );

    expect(screen.getByText("Carol さんの招待リンクを発行しました")).toBeDefined();
    expect(screen.getByLabelText("招待リンク")).toHaveProperty("value", issuedUrl);
  });
});

describe("組織のメンバーの画面（role: member）", () => {
  it("管理の操作を出さず、組織の管理者に頼むよう案内する", () => {
    renderView({
      members: { rows, status: "ready" },
      org: "active",
      organization: lab,
      role: "member",
    });

    expect(screen.getByText("あなたはこの組織のメンバーです")).toBeDefined();
    expect(screen.queryByLabelText("招待する人の名前")).toBeNull();
    expect(screen.queryByRole("button", { name: "tanaka を除外" })).toBeNull();
  });

  it("メンバーの一覧の失敗を出し、再読み込みできる", () => {
    const onRetry = vi.fn();
    const members = { message: "通信できませんでした。", onRetry, status: "error" } as const;
    renderView({ members, org: "active", organization: lab, role: "member" });

    fireEvent.click(screen.getByRole("button", { name: "もう一度読み込む" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
  });
});
