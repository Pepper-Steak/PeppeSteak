// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と合成データを使用。
import { describe, expect, it, vi } from "vitest";
import {
  type BorrowerLending,
  createLenderBorrowers,
  type GuardedTermsUpdate,
  type LenderBorrowersPort,
} from "../application/lending/lenderBorrowers.ts";

const conflict = 409;
const before: BorrowerLending = {
  borrowerId: "sample-user",
  borrowerKind: "user",
  expiresAt: "2030-12-08T00:00:00Z",
  id: "sample-lending",
  limits: { cpuCores: 4, instanceCount: 2, memoryMiB: 2048, publicNameCount: 1, storageGiB: 32 },
  status: "active",
  usage: { cpuCores: 0, instanceCount: 0, memoryMiB: 0, publicNameCount: 0, storageGiB: 0 },
};
const changeLimits: GuardedTermsUpdate["patch"] = { limits: { ...before.limits, memoryMiB: 4096 } };
const newExpiry = "2030-12-09T00:00:00Z";
const changeExpiry: GuardedTermsUpdate["patch"] = { expiresAt: newExpiry };

const setup = (current: BorrowerLending): LenderBorrowersPort => ({
  act: vi.fn(),
  get: vi.fn(async () => ({ data: current, kind: "success" }) as const),
  instances: vi.fn(),
  list: vi.fn(),
  updateTerms: vi.fn(async () => ({ data: current, kind: "success" }) as const),
});

describe("貸出条件の保存前確認", () => {
  it.each([
    { current: { ...before, expiresAt: newExpiry }, patch: changeExpiry },
    { current: { ...before, limits: { ...before.limits, cpuCores: 6 } }, patch: changeLimits },
  ])("今回の更新対象が変わっていれば、保存せず競合を返す", async ({ current, patch }) => {
    const port = setup(current);
    const useCases = createLenderBorrowers(port, vi.fn());
    expect(await useCases.updateTerms({ before, patch })).toStrictEqual({
      code: "request.concurrent_update",
      errors: [],
      kind: "problem",
      status: conflict,
    });
    expect(port.get).toHaveBeenCalledExactlyOnceWith(before.id);
    expect(port.updateTerms).not.toHaveBeenCalled();
  });

  it("別の条件だけが更新されていれば変更した条件だけ保存する", async () => {
    const port = setup({ ...before, expiresAt: newExpiry });
    const useCases = createLenderBorrowers(port, vi.fn());
    expect((await useCases.updateTerms({ before, patch: changeLimits })).kind).toBe("success");
    expect(port.updateTerms).toHaveBeenCalledExactlyOnceWith(before.id, changeLimits);
  });
});
