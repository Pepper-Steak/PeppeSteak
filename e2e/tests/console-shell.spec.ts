// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と開発専用セッションを使う。

import type { Page, TestInfo } from "@playwright/test";
import { expect, test as it } from "@playwright/test";
import { login, originOf } from "../fixtures/session.ts";

const loginPath = /\/console\/login$/u;
const borrowerKeys = /\/console\/borrower\/keys\?tab=1#keys$/u;
const lenderHome = /\/console\/lender$/u;

const restoreExpiredSession = async (page: Page, testInfo: TestInfo): Promise<void> => {
  await page.goto("/console/borrower/keys?tab=1#keys");
  await expect(page.getByRole("heading", { name: "ログインが必要です" })).toBeVisible();
  await page.getByRole("button", { name: "ログインし直す" }).click();
  await expect(page).toHaveURL(loginPath);
  await expect(page.getByRole("heading", { name: "ログイン", exact: true })).toBeVisible();
  await login(page.request, "dev-alice", originOf(testInfo.project.use.baseURL));
  await page.reload();
  await expect(page).toHaveURL(borrowerKeys);
};

it.describe("管理画面の枠", () => {
  it("未ログインで入口を開くとログイン画面へ移る", async ({ page }) => {
    await page.goto("/console/");
    await expect(page).toHaveURL(loginPath);
    await expect(page.getByRole("heading", { name: "ログイン", exact: true })).toBeVisible();
  });

  it("セッション切れのあとに元の画面へ戻り、借り手のメニューを使える", async ({
    page,
  }, testInfo) => {
    await restoreExpiredSession(page, testInfo);
    await expect(page.getByText("持ち主: 個人（dev-alice）")).toBeVisible();
    await page.getByRole("link", { name: "VM" }).click();
    await expect(page.getByRole("heading", { level: 1, name: "VM（仮想マシン）" })).toBeVisible();
  });

  it("貸し手を専用ホームへ送り、別の役割の画面を保護する", async ({ page }, testInfo) => {
    await login(page.request, "dev-owner", originOf(testInfo.project.use.baseURL));
    await page.goto("/console/");
    await expect(page).toHaveURL(lenderHome);
    await expect(page.getByRole("navigation", { name: "貸し手のメニュー" })).toBeVisible();
    await page.getByRole("link", { exact: true, name: "提供ホスト" }).click();
    await expect(page.getByRole("heading", { name: "提供ホスト" })).toBeVisible();
    await page.goto("/console/borrower/keys");
    await expect(page.getByRole("heading", { name: "このページは見られません" })).toBeVisible();
  });
});
