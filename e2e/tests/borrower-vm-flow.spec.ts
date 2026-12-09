// biome-ignore-all lint/security/noSecrets: 借り手 VM フローの合成 API 応答を使う。
import { expect, test as it, type Page, type Request, type Route } from "@playwright/test";
import { login, originOf } from "../fixtures/session.ts";

const borrowerId = "dev-alice";
const instanceId = "vm-demo";
const createdAt = "2026-12-08T00:00:00.000Z";
const acceptedStatus = 202;

interface LendingResponse {
  readonly borrower: { readonly id: string; readonly kind: "user" };
  readonly expiresAt: string;
  readonly id: string;
  readonly limits: {
    readonly cpuCores: number;
    readonly instanceCount: number;
    readonly memoryMiB: number;
    readonly publicNameCount: number;
    readonly storageGiB: number;
  };
  readonly status: "active";
  readonly usage: {
    readonly cpuCores: number;
    readonly instanceCount: number;
    readonly memoryMiB: number;
    readonly publicNameCount: number;
    readonly storageGiB: number;
  };
}

interface CatalogTemplate {
  readonly id: string;
  readonly name: string;
}

interface CatalogSize extends CatalogTemplate {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
}

interface InstanceResponse {
  readonly activeOperationId: null;
  readonly borrower: { readonly id: string; readonly kind: "user" };
  readonly createdAt: string;
  readonly desiredState: "running";
  readonly id: string;
  readonly ipAddress: string;
  readonly keyLookupEnabled: boolean;
  readonly lendingId: string;
  readonly lifecycle: "ready";
  readonly name: string;
  readonly observedAt: string;
  readonly observedState: "running";
  readonly sizeId: string;
  readonly templateId: string;
}

interface MockResponse {
  readonly status: number;
  readonly body: unknown;
}

interface MockState {
  createdName: string;
}

const lending: LendingResponse = {
  borrower: { id: borrowerId, kind: "user" },
  expiresAt: "2027-01-08T00:00:00.000Z",
  id: "lending-demo",
  limits: {
    cpuCores: 8,
    instanceCount: 4,
    memoryMiB: 16_384,
    publicNameCount: 3,
    storageGiB: 200,
  },
  status: "active",
  usage: {
    cpuCores: 0,
    instanceCount: 0,
    memoryMiB: 0,
    publicNameCount: 0,
    storageGiB: 0,
  },
};

const template: CatalogTemplate = { id: "linux", name: "Linux" };
const size: CatalogSize = {
  cpuCores: 2,
  id: "small",
  memoryMiB: 2048,
  name: "Small",
  storageGiB: 20,
};
const viewerResponse: unknown = {
  borrowers: [{ displayName: "Alice", id: borrowerId, kind: "user", organizationAdmin: false }],
  canCreateOrganization: false,
  displayName: "Alice",
  id: borrowerId,
  role: "borrower",
};
const connectionResponse: unknown = {
  bastionHost: "bastion.example.test",
  bastionHostKeyFingerprint: "SHA256:bastion",
  bastionPort: 2222,
  bastionUser: "alice",
  instanceAddress: "192.0.2.10",
  instanceHostKeyFingerprint: "SHA256:vm",
  instanceUser: "ubuntu",
  status: "ready",
};

const instanceFor = (name: string): InstanceResponse => ({
  // biome-ignore lint/nursery/noNull: API schema uses null when no operation is active.
  activeOperationId: null,
  borrower: { id: borrowerId, kind: "user" },
  createdAt,
  desiredState: "running",
  id: instanceId,
  ipAddress: "192.0.2.10",
  keyLookupEnabled: true,
  lendingId: "lending-demo",
  lifecycle: "ready",
  name,
  observedAt: createdAt,
  observedState: "running",
  sizeId: size.id,
  templateId: template.id,
});

const createInstanceOperation = (request: Request, state: MockState): MockResponse => {
  state.createdName = String(request.postDataJSON().name);
  return {
    body: {
      borrower: { id: borrowerId, kind: "user" },
      createdAt,
      // biome-ignore lint/nursery/noNull: API schema represents no failure with null.
      failure: null,
      id: "operation-demo",
      kind: "create_instance",
      lendingId: "lending-demo",
      requestedBy: borrowerId,
      status: "succeeded",
      steps: [],
      target: { id: instanceId, type: "instance" },
      updatedAt: createdAt,
    },
    status: acceptedStatus,
  };
};

const responseFor = (request: Request, state: MockState): MockResponse | undefined => {
  const path = new URL(request.url()).pathname;
  switch (`${request.method()} ${path}`) {
    case "GET /api/v1/me":
      return { body: viewerResponse, status: 200 };
    case `GET /api/v1/borrowers/${borrowerId}/lending`:
      return { body: lending, status: 200 };
    case "GET /api/v1/catalog/templates":
      return { body: { items: [template] }, status: 200 };
    case "GET /api/v1/catalog/sizes":
      return { body: { items: [size] }, status: 200 };
    case `GET /api/v1/borrowers/${borrowerId}/instances`:
      return { body: { items: [] }, status: 200 };
    case `POST /api/v1/borrowers/${borrowerId}/instances`:
      return createInstanceOperation(request, state);
    case `GET /api/v1/instances/${instanceId}`:
      return { body: instanceFor(state.createdName), status: 200 };
    case `GET /api/v1/instances/${instanceId}/connection`:
      return { body: connectionResponse, status: 200 };
    case `GET /api/v1/borrowers/${borrowerId}/endpoints`:
      return { body: { items: [] }, status: 200 };
    default:
      return undefined;
  }
};

const routeBorrowerApi =
  (state: MockState): ((route: Route) => Promise<void>) =>
  async (route: Route): Promise<void> => {
    const response = responseFor(route.request(), state);
    if (response === undefined) {
      await route.continue();
      return;
    }
    await route.fulfill({
      body: JSON.stringify(response.body),
      contentType: "application/json",
      status: response.status,
    });
  };

const createVmFromList = async (page: Page): Promise<void> => {
  await page.goto("/console/borrower/vms");
  await expect(page.getByRole("heading", { level: 1, name: "VM（仮想マシン）" })).toBeVisible();
  const createLink = page
    .getByRole("region", { name: "VM を管理" })
    .locator(".ps-section__head")
    .getByRole("link", { name: "VM を作成" });
  await createLink.click();
  await page.getByRole("textbox", { name: "VM の名前" }).fill("demo-vm");
  await page.getByRole("button", { name: "VM を作成" }).click();
};

const expectVmDetails = async (page: Page): Promise<void> => {
  await expect(page).toHaveURL(new RegExp(`/console/borrower/vms/${instanceId}$`, "u"));
  await expect(page.getByRole("heading", { exact: true, name: "demo-vm" })).toBeVisible();
  await expect(page.getByText("SSH 設定例")).toBeVisible();
};

it.describe("借り手の VM 操作", () => {
  it("一覧から VM を作成して詳細を開ける", async ({ page }, testInfo) => {
    await login(page.request, borrowerId, originOf(testInfo.project.use.baseURL));
    const state: MockState = { createdName: "" };
    await page.route("**/api/v1/**", routeBorrowerApi(state));
    await createVmFromList(page);
    await expectVmDetails(page);
    expect(state.createdName).toBe("demo-vm");
  });
});
