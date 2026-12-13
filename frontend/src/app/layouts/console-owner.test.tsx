// biome-ignore-all lint/security/noSecrets: 合成の応答と日本語のテスト名を使う。
import { fireEvent, screen } from "@testing-library/react";
import { HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import { lendingOptions } from "../../api/lending.ts";
import type { components } from "../../api/schema.gen.ts";
import { ownerChoices } from "../../features/identity/owner.ts";
import { ownerKey, selectOwner } from "../../features/identity/ownerSelection.ts";
import { browserOwnerPreference } from "../../shell/layouts/consolePreferences.ts";
import {
  listenConsole,
  mockMe,
  mockSshKeys,
  organization,
  personal,
} from "../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "../../testing/mockApi.ts";
import { renderConsole } from "../../testing/renderApiContainer.tsx";

type ConsoleQueryClient = ReturnType<typeof renderConsole>["queryClient"];

const cachedLendingStatus = (
  queryClient: ConsoleQueryClient,
  borrower: typeof personal | typeof organization,
): string | undefined => {
  const lending = queryClient.getQueryData(lendingOptions(borrower).queryKey);
  if (lending?.kind === "present") {
    return lending.status;
  }
  return undefined;
};

const limits = {
  cpuCores: 2,
  instanceCount: 2,
  memoryMiB: 2048,
  publicNameCount: 1,
  storageGiB: 20,
};
const okStatus = 200;
const usage = { cpuCores: 0, instanceCount: 0, memoryMiB: 0, publicNameCount: 0, storageGiB: 0 };

const lendingFor = (borrowerId: string): components["schemas"]["Lending"] => {
  const common = { expiresAt: "2027-12-01T00:00:00Z", id: "lending", limits, usage };
  if (borrowerId === organization.id) {
    return { ...common, borrower: { id: borrowerId, kind: organization.kind }, status: "paused" };
  }
  return { ...common, borrower: { id: borrowerId, kind: personal.kind }, status: "active" };
};

describe("持ち主の選択", () => {
  it("候補の先頭は本人で、他人の個人候補と重複を除く", () => {
    const choices = ownerChoices(personal.id, [
      organization,
      { ...personal, id: "bob" },
      personal,
      organization,
    ]);
    expect(choices).toStrictEqual([personal, organization]);
  });

  it("所属がなくなったら個人を選ぶ", () => {
    expect(selectOwner([personal], ownerKey(organization))).toStrictEqual(personal);
    expect(selectOwner([personal, organization], ownerKey(organization))).toStrictEqual(
      organization,
    );
  });
});

const listenOwners = (borrowerIds: string[]): ReturnType<typeof listenConsole> =>
  listenConsole(
    mockMe("borrower", [personal, organization]),
    mockSshKeys(),
    mockApiJson("get", "/borrowers/{borrowerId}/instances", okStatus, { body: { items: [] } }),
    mockApiJson("get", "/borrowers/{borrowerId}/operations", okStatus, { body: { items: [] } }),
    http.get<{ borrowerId: string }>(
      `${mockApiOrigin}/api/v1/borrowers/:borrowerId/lending`,
      ({ params }) => {
        const id = params.borrowerId;
        borrowerIds.push(id);
        return HttpResponse.json<components["schemas"]["Lending"]>(lendingFor(id));
      },
    ),
  );

const closeOwnerTest = (server: ReturnType<typeof listenOwners>): void => {
  localStorage.clear();
  server.close();
};

describe("持ち主の表示", () => {
  it("持ち主がいないときは共通レイアウトで案内する", async () => {
    const requested: string[] = [];
    const server = listenConsole(
      mockMe("borrower", []),
      mockApiJson("get", "/borrowers/{borrowerId}/endpoints", okStatus, {
        body: { items: [] },
        inspect: (request: Request): void => {
          requested.push(request.url);
        },
      }),
    );
    try {
      renderConsole("/console/borrower/publications");
      expect(await screen.findByText("表示できる持ち主がありません。")).toBeDefined();
      expect(requested).toStrictEqual([]);
    } finally {
      closeOwnerTest(server);
    }
  });
});

describe("持ち主と API の対象", () => {
  it("切り替え後は組織の貸出を取得する", async () => {
    const ids: string[] = [];
    const server = listenOwners(ids);
    try {
      const { queryClient } = renderConsole("/console/borrower");
      await screen.findByText("状態: 貸出中");
      fireEvent.change(screen.getByRole("combobox"), { target: { value: ownerKey(organization) } });
      expect(await screen.findByText("状態: 一時停止中")).toBeDefined();
      expect({
        forOrganization: cachedLendingStatus(queryClient, organization),
        forPersonal: cachedLendingStatus(queryClient, personal),
        requested: ids,
      }).toStrictEqual({
        forOrganization: "paused",
        forPersonal: "active",
        requested: [personal.id, organization.id],
      });
    } finally {
      closeOwnerTest(server);
    }
  });

  it("保存した持ち主で画面を開く", async () => {
    browserOwnerPreference.save(personal.id, ownerKey(organization));
    const ids: string[] = [];
    const server = listenOwners(ids);
    try {
      renderConsole("/console/borrower");
      expect(await screen.findByText("状態: 一時停止中")).toBeDefined();
      expect(ids).toStrictEqual([organization.id]);
      expect(screen.getByText("持ち主: Lab（組織）")).toBeDefined();
    } finally {
      closeOwnerTest(server);
    }
  });

  it("組織を選んでいても接続の鍵では個人の持ち主を表示する", async () => {
    const server = listenConsole(mockMe("borrower", [personal, organization]), mockSshKeys());
    try {
      renderConsole("/console/borrower/keys");
      await screen.findByRole("heading", { level: 1 });
      fireEvent.change(screen.getByRole("combobox"), {
        target: { value: ownerKey(organization) },
      });
      expect(screen.getByText("持ち主: 個人（Alice）")).toBeDefined();
      expect(screen.queryByText("持ち主: Lab（組織）")).toBeNull();
    } finally {
      closeOwnerTest(server);
    }
  });
});
