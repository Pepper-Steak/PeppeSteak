import { fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import type { Organization } from "../../../application/identity/organizations.ts";
import { LenderOrganizationsPresentational } from "./LenderOrganizationsPresentational.tsx";
import type {
  ConversionPanel,
  LenderOrganizationsProps,
  ListState,
  TermsPanel,
} from "./lenderOrganizationTypes.ts";

const now = new Date("2026-12-08T03:00:00Z");

const pending: Organization = {
  applicantId: "kato",
  createdAt: "2026-12-07T03:00:00Z",
  githubOrg: undefined,
  googleAccounts: { domain: undefined, mode: "invited_only" },
  id: "org_pending",
  kind: "invitation",
  memberCount: 1,
  name: "ml-lab",
  purpose: "研究室で機械学習の実験",
  status: "pending",
  workspaceMembersCanCreateOrganizations: false,
};
const approved: Organization = {
  ...pending,
  id: "org_club",
  name: "robo-club",
  status: "approved",
};

const ready = <T,>(items: readonly T[]): ListState<T> => ({ items, status: "ready" });

const props = (overrides: Partial<LenderOrganizationsProps> = {}): LenderOrganizationsProps => ({
  applications: ready([pending]),
  installations: { creatingOrgId: undefined, error: undefined, list: ready([]), onCreate: vi.fn() },
  now,
  onConvert: vi.fn(),
  onSettings: vi.fn(),
  onLend: vi.fn(),
  onReview: vi.fn(),
  organizations: ready([{ lendingStatus: undefined, organization: approved }]),
  outcome: { kind: "none" },
  panel: { kind: "none" },
  ...overrides,
});

const termsPanel = (onSubmit: () => void): TermsPanel => ({
  error: undefined,
  google: {
    canCreate: false,
    domain: "",
    domainError: undefined,
    mode: "invited_only",
    onCanCreateChange: vi.fn(),
    onDomainChange: vi.fn(),
    onModeChange: vi.fn(),
  },
  kind: "approve",
  onClose: vi.fn(),
  onSubmit,
  organization: pending,
  rejection: {
    busy: false,
    confirming: false,
    onCancel: vi.fn(),
    onConfirm: vi.fn(),
    onReject: vi.fn(),
  },
  submitting: false,
  terms: {
    errors: { expiresOn: "期限を YYYY-MM-DD の形で入力してください。" },
    onChange: vi.fn(),
    terms: {
      cpuCores: "4",
      expiresOn: "",
      instanceCount: "4",
      memoryGiB: "8",
      publicNameCount: "2",
      storageGiB: "100",
    },
  },
});

describe("組織の画面（貸し手）の一覧", () => {
  it("申請を並べ、承認の検討を開ける", () => {
    const view = props();
    render(<LenderOrganizationsPresentational {...view} />);

    const table = screen.getByRole("table", { name: "組織の申請" });
    expect(within(table).getByText("研究室で機械学習の実験")).toBeDefined();
    fireEvent.click(within(table).getByRole("button", { name: "承認を検討" }));
    expect(view.onReview).toHaveBeenCalledWith(pending);
  });

  it("貸出のない組織には貸出を付ける操作を出す", () => {
    const view = props();
    render(<LenderOrganizationsPresentational {...view} />);

    const table = screen.getByRole("table", { name: "組織" });
    expect(within(table).getByText("貸出なし")).toBeDefined();
    fireEvent.click(within(table).getByRole("button", { name: "貸出を付ける" }));
    expect(view.onLend).toHaveBeenCalledWith(approved);
  });

  it("申請が0件のとき・読み込み中・失敗を出す", () => {
    const onRetry = vi.fn();
    render(
      <LenderOrganizationsPresentational
        {...props({
          applications: ready([]),
          installations: {
            creatingOrgId: undefined,
            error: undefined,
            list: { message: "GitHub App がまだつながっていません。", onRetry, status: "error" },
            onCreate: vi.fn(),
          },
          organizations: { status: "loading" },
        })}
      />,
    );

    expect(screen.getByText("承認を待つ申請はありません")).toBeDefined();
    expect(screen.getByRole("status", { name: "組織を読み込み中" })).toBeDefined();
    expect(screen.getByText("GitHub App がまだつながっていません。")).toBeDefined();
  });
});

describe("組織の画面（貸し手）の承認", () => {
  it("上限と期限と Google の扱いを入力して承認する", () => {
    const onSubmit = vi.fn();
    render(<LenderOrganizationsPresentational {...props({ panel: termsPanel(onSubmit) })} />);

    expect(screen.getByText("ml-lab を承認する")).toBeDefined();
    expect(screen.getByLabelText("vCPU")).toHaveProperty("value", "4");
    expect(screen.getByText("期限を YYYY-MM-DD の形で入力してください。")).toBeDefined();
    expect(screen.getByText("「Workspace 全体」から入った人が、組織を作れるか")).toBeDefined();
    expect(
      screen.getByText("既定。「Workspace 全体」から入った人は、組織を作れません。"),
    ).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "承認" }));
    expect(onSubmit).toHaveBeenCalledTimes(1);
  });

  it("貸出だけ失敗したら、承認済みで貸出がないことと付け直し方を出す", () => {
    const outcome = {
      kind: "lendingFailed",
      message: "貸出の上限に達しています。",
      name: "ml-lab",
    } as const;
    render(<LenderOrganizationsPresentational {...props({ outcome })} />);

    expect(screen.getByText("ml-lab は承認しましたが、貸出を付けられませんでした")).toBeDefined();
  });

  it("承認済みの組織に貸出を付けた結果を承認と区別する", () => {
    render(
      <LenderOrganizationsPresentational
        {...props({ outcome: { kind: "lendingAttached", name: "robo-club" } })}
      />,
    );

    expect(screen.getByText("robo-club に貸出を付けました")).toBeDefined();
  });

  it("github の Org 連携への切り替えを組織の作成と区別する", () => {
    render(
      <LenderOrganizationsPresentational
        {...props({ outcome: { kind: "converted", name: "robo-club" } })}
      />,
    );

    expect(screen.getByText("robo-club を GitHub の Org 連携に切り替えました")).toBeDefined();
  });
});

describe("組織の画面（貸し手）の GitHub の Org 連携", () => {
  it("切り替える前に外れる人を出し、名前の入力で確定する", () => {
    const panel = conversionPanel();
    render(<LenderOrganizationsPresentational {...props({ panel })} />);

    expect(screen.getByText("tanaka")).toBeDefined();
    expect(screen.getByRole("button", { name: "切り替える" })).toHaveProperty("disabled", true);
  });
});

const conversionPanel = (): ConversionPanel => ({
  choices: [{ githubOrg: { id: "42", name: "pepper" }, organizationId: undefined }],
  converting: false,
  error: undefined,
  kind: "convert",
  onClose: vi.fn(),
  onConfirm: vi.fn(),
  onSelect: vi.fn(),
  organization: approved,
  preview: ready([
    {
      organizationAdminCount: 1,
      confirmation: "preview-lab",
      removedMembers: [
        {
          active: true,
          displayName: "tanaka",
          memberships: [],
          organizationAdmin: false,
          organizationAdminAssigned: false,
          userId: "tanaka",
        },
      ],
      unusedInvitationCount: 2,
    },
  ]),
  selectedOrgId: "42",
});

describe("組織の GitHub Org 切り替えの確認", () => {
  it("選んだ連携先が変わると確認名を入れ直す", () => {
    const panel = conversionPanel();
    const choices = [
      ...panel.choices,
      { githubOrg: { id: "43", name: "robo" }, organizationId: undefined },
    ];
    const { rerender } = render(
      <LenderOrganizationsPresentational {...props({ panel: { ...panel, choices } })} />,
    );
    fireEvent.change(screen.getByRole("textbox"), { target: { value: approved.name } });
    expect(screen.getByRole("button", { name: "切り替える" })).toHaveProperty("disabled", false);
    rerender(
      <LenderOrganizationsPresentational
        {...props({ panel: { ...panel, choices, selectedOrgId: "43" } })}
      />,
    );
    expect(screen.getByRole("button", { name: "切り替える" })).toHaveProperty("disabled", true);
  });

  it("連携先が未選択なら切り替えを確定できない", () => {
    const panel = { ...conversionPanel(), selectedOrgId: "" };
    render(<LenderOrganizationsPresentational {...props({ panel })} />);
    expect(screen.queryByRole("button", { name: "切り替える" })).toBeNull();
  });
});

describe("承認済み組織の貸出状態", () => {
  it.each([
    ["active", "貸出中"],
    ["paused", "一時停止中"],
    ["terminating", "終了処理中"],
  ] as const)("%s の状態を表示し、重ねて貸し出さない", (lendingStatus, label) => {
    render(
      <LenderOrganizationsPresentational
        {...props({
          organizations: ready([{ lendingStatus, organization: approved }]),
        })}
      />,
    );
    expect(screen.getByText(label)).toBeDefined();
    expect(screen.queryByRole("button", { name: "貸出を付ける" })).toBeNull();
  });
});
