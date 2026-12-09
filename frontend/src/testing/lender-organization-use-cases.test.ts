// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と合成の値を使う。
import { describe, expect, it, vi } from "vitest";
import type { ApiResult } from "../application/api/ApiResult.ts";
import {
  createLenderOrganizationUseCases,
  type LenderOrganizationPort,
} from "../application/identity/lenderOrganizations.ts";
import type { Organization } from "../application/identity/organizations.ts";
import type { LendingSummary, LendingTerms } from "../application/lending/lendingAdmin.ts";

const conflict = 409;
const organization: Organization = {
  applicantId: "kato",
  createdAt: "2026-12-07T00:00:00Z",
  githubOrg: undefined,
  googleAccounts: { domain: undefined, mode: "invited_only" },
  id: "org_lab",
  kind: "invitation",
  memberCount: 1,
  name: "ml-lab",
  purpose: "研究",
  status: "approved",
  workspaceMembersCanCreateOrganizations: false,
};
const summary: LendingSummary = {
  borrowerId: "org_lab",
  borrowerKind: "organization",
  expiresAt: "2027-03-31T14:59:59Z",
  id: "lending",
  status: "active",
};
const failure = {
  code: "lending.already_exists",
  errors: [],
  kind: "problem",
  status: conflict,
} as const;
const approval = {
  googleAccounts: { domain: undefined, mode: "invited_only" },
  workspaceMembersCanCreateOrganizations: false,
} as const;
const terms: LendingTerms = {
  expiresAt: summary.expiresAt,
  limits: { cpuCores: 4, instanceCount: 4, memoryMiB: 8192, publicNameCount: 2, storageGiB: 100 },
};

const port = (approve: ApiResult<Organization>): LenderOrganizationPort => ({
  approve: vi.fn(() => Promise.resolve(approve)),
  convertToGitHub: vi.fn(),
  updateSettings: vi.fn(),
  createGitHubOrganization: vi.fn(),
  list: vi.fn(),
  listInstallations: vi.fn(),
  previewConversion: vi.fn(),
  reject: vi.fn(),
});

describe("承認と貸出の作成", () => {
  it("承認してから貸出を作る", async () => {
    const createForOrganization = vi.fn(() =>
      Promise.resolve<ApiResult<LendingSummary>>({ data: summary, kind: "success" }),
    );
    const useCases = createLenderOrganizationUseCases(
      port({ data: organization, kind: "success" }),
      { createForOrganization },
    );

    expect(await useCases.approveAndLend("org_lab", approval, terms)).toStrictEqual({
      kind: "lent",
    });
    expect(createForOrganization).toHaveBeenCalledExactlyOnceWith("org_lab", terms);
  });

  it("承認に失敗したら貸出を作らない", async () => {
    const createForOrganization = vi.fn();
    const useCases = createLenderOrganizationUseCases(port(failure), { createForOrganization });

    expect(await useCases.approveAndLend("org_lab", approval, terms)).toStrictEqual({
      failure,
      kind: "approvalFailed",
    });
    expect(createForOrganization).not.toHaveBeenCalled();
  });

  it("貸出だけ失敗したら、承認済みで貸出のない状態として返す", async () => {
    const createForOrganization = vi.fn(() => Promise.resolve<ApiResult<LendingSummary>>(failure));
    const useCases = createLenderOrganizationUseCases(
      port({ data: organization, kind: "success" }),
      { createForOrganization },
    );

    expect(await useCases.approveAndLend("org_lab", approval, terms)).toStrictEqual({
      failure,
      kind: "lendingFailed",
    });
  });
});
