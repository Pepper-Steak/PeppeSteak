// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と画面の文言を使う。

import type { APIResponse, Browser, Page, TestInfo } from "@playwright/test";
import { expect, test as it } from "@playwright/test";
import { login, originOf, sameOriginHeaders } from "../fixtures/session.ts";

const created = 201;
const ok = 200;
const organizationName = "e2e-lab";
const ownerSelectLabel = "持ち主";
const mainArea = "#ps-main";
const organizationRow = /e2e-lab/u;
const tokenLink = /token=/u;

/** JSON の応答から、入れ子の文字列の値を取り出す。 */
const stringAt = async (response: APIResponse, ...path: readonly string[]): Promise<string> => {
  let value: unknown = await response.json();
  for (const key of path) {
    if (typeof value !== "object" || value === null || !(key in value)) {
      throw new Error(`応答に ${path.join(".")} がありません`);
    }
    value = Reflect.get(value, key);
  }
  if (typeof value !== "string") {
    throw new Error(`応答の ${path.join(".")} が文字列ではありません`);
  }
  return value;
};

/** 貸し手が新しい借り手を登録し、その借り手として画面を開く（共有の開発ユーザーを組織に入れない）。 */
const registerApplicant = async (browser: Browser, origin: string): Promise<Page> => {
  const context = await browser.newContext();
  const ownerSession = await login(context.request, "dev-owner", origin);
  const response = await context.request.post("/api/v1/admin/users", {
    data: { displayName: "E2E Applicant" },
    headers: sameOriginHeaders(ownerSession, origin),
  });
  expect(response.status()).toBe(created);
  const userId = await stringAt(response, "user", "id");
  await context.clearCookies();
  await login(context.request, userId, origin);
  return context.newPage();
};

const apply = async (page: Page): Promise<void> => {
  await page.goto("/console/borrower/organizations");
  await page.getByRole("textbox", { name: "組織の名前" }).fill(organizationName);
  await page.getByRole("textbox", { name: "目的" }).fill("E2E の組織");
  await page.getByRole("button", { name: "組織を申請" }).click();
  await expect(
    page.locator(mainArea).getByText(`${organizationName} の申請は、貸し手の承認待ちです`),
  ).toBeVisible();
};

const ownerPage = async (browser: Browser, origin: string): Promise<Page> => {
  const context = await browser.newContext();
  await login(context.request, "dev-owner", origin);
  return context.newPage();
};

const approve = async (browser: Browser, origin: string): Promise<void> => {
  const page = await ownerPage(browser, origin);
  await page.goto("/console/lender/organizations");
  const applications = page.getByRole("table", { name: "組織の申請" });
  const row = applications.getByRole("row", { name: organizationRow });
  await row.getByRole("button", { name: "承認を検討" }).click();
  await page.getByRole("textbox", { name: "期限" }).fill("2030-03-31");
  await page.getByRole("button", { exact: true, name: "承認" }).click();
  await expect(
    page.locator(mainArea).getByText(`${organizationName} を承認し、貸出を付けました`),
  ).toBeVisible();
  await saveWorkspaceSettings(page);
  await page.context().close();
};

const saveWorkspaceSettings = async (page: Page): Promise<void> => {
  const row = page
    .getByRole("table", { name: "組織", exact: true })
    .getByRole("row", { name: organizationRow });
  await row.getByRole("button", { name: "参加設定を変える" }).click();
  await page.getByText("Workspace 全体", { exact: true }).click();
  await page.getByRole("textbox", { name: "Workspace のドメイン" }).fill("lab.example.jp");
  await page.getByRole("button", { name: "設定を保存" }).click();
  await page.locator(mainArea).getByText(`${organizationName} の参加設定を保存しました`).waitFor();
};

const inviteMember = async (page: Page): Promise<void> => {
  await page.goto("/console/borrower/organizations");
  await page.getByLabel(ownerSelectLabel).selectOption({ label: `${organizationName}（組織）` });
  const members = page.getByRole("table", { name: "メンバー" });
  await expect(members.getByText("E2E Applicant（あなた）")).toBeVisible();
  await page.getByRole("textbox", { name: "招待する人の名前" }).fill("Carol");
  await page.getByRole("button", { name: "招待リンクを発行" }).click();
  await expect(
    page.locator(mainArea).getByText("Carol さんの招待リンクを発行しました"),
  ).toBeVisible();
  await expect(page.getByRole("textbox", { name: "招待リンク" })).toHaveValue(tokenLink);
};

/** 承認した組織に貸出が付き、メンバーが組織の借り手として貸出を見られる。 */
const organizationLendingStatus = async (page: Page): Promise<number> => {
  const organizations = await page.request.get("/api/v1/organizations");
  expect(organizations.status()).toBe(ok);
  const organizationId = await stringAt(organizations, "items", "0", "id");
  const lending = await page.request.get(`/api/v1/borrowers/${organizationId}/lending`);
  return lending.status();
};

it.describe("組織での利用", () => {
  it("組織を申請し、貸し手が承認して貸出を付け、組織の管理者が招待リンクを発行する", async ({
    browser,
  }, testInfo: TestInfo) => {
    const origin = originOf(testInfo.project.use.baseURL);
    const applicant = await registerApplicant(browser, origin);

    await apply(applicant);
    await approve(browser, origin);
    await inviteMember(applicant);
    expect(await organizationLendingStatus(applicant)).toBe(ok);
  });
});
