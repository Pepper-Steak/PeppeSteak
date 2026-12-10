// biome-ignore-all lint/security/noSecrets: 合成データと画面上の文言。
import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../infrastructure/api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "./consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "./mockApi.ts";
import { renderConsole } from "./renderApiContainer.tsx";

type Lending = components["schemas"]["Lending"];
type Patch = components["schemas"]["UpdateLendingRequest"];
const terms = {
  cpuCores: 4,
  instanceCount: 2,
  memoryMiB: 2048,
  publicNameCount: 1,
  storageGiB: 32,
};
const original: Lending = {
  borrower: { id: "fixture-user", kind: "user" },
  expiresAt: "2030-12-08T00:00:00Z",
  id: "fixture-lending",
  limits: terms,
  status: "active",
  usage: terms,
};
const borrowerName = "Test Borrower";
const path = "/console/lender/borrowers";
const lendingApi = `${mockApiOrigin}/api/v1/admin/lendings`;
const itemApi = `${lendingApi}/${original.id}`;
const saveLabel = "期限と上限を保存";
const memoryLabel = "メモリ（GiB）";

const relatedHandlers = (): readonly HttpHandler[] => [
  mockMe("owner"),
  mockApiJson("get", "/admin/action-required", ok, { body: { items: [] } }),
  mockApiJson("get", "/admin/users", ok, {
    body: {
      items: [
        {
          displayName: borrowerName,
          externalIdentities: [],
          id: original.borrower.id,
          role: "borrower",
        },
      ],
    },
  }),
  mockApiJson("get", "/admin/organizations", ok, { body: { items: [] } }),
  mockApiJson("get", "/admin/lendings/{lendingId}/instances", ok, { body: { items: [] } }),
];

const openForm = async (): Promise<void> => {
  renderConsole(path);
  fireEvent.click(await screen.findByRole("button", { name: `${borrowerName} の設定` }));
  await screen.findByRole("textbox", { name: memoryLabel });
};
const saveMemory = (value: string): void => {
  fireEvent.input(screen.getByRole("textbox", { name: memoryLabel }), { target: { value } });
  fireEvent.click(screen.getByRole("button", { name: saveLabel }));
};

const showMemoryError = async (): Promise<void> => {
  saveMemory("0");
  await screen.findByText("1 以上の整数を入力してください。");
};
const mockedLending = (): {
  readonly server: ReturnType<typeof listenConsole>;
  readonly sent: readonly Patch[];
  readonly externalChange: () => void;
} => {
  const sent: Patch[] = [];
  let record = original;
  const server = listenConsole(
    ...relatedHandlers(),
    http.get(lendingApi, () => HttpResponse.json({ items: [record] })),
    http.get(itemApi, () => HttpResponse.json(record)),
    http.patch<never, Patch, Lending>(itemApi, async ({ request }) => {
      // The fixture feeds only validated OpenAPI values from the real form.
      const patch = await request.json();
      sent.push(patch);
      record = { ...record, ...patch };
      return HttpResponse.json(record);
    }),
  );
  const externalChange = (): void => {
    record = { ...record, limits: { ...record.limits, cpuCores: 12 } };
  };
  return { externalChange, sent, server };
};

describe("貸出の条件を編集", () => {
  it("変更した上限だけを MiB で保存し、前の上限へ戻す", async () => {
    const { sent, server } = mockedLending();
    try {
      await openForm();
      saveMemory("4");
      fireEvent.click(await screen.findByRole("button", { name: "元に戻す" }));
      await screen.findAllByText("変更を元に戻しました。");
      expect(sent).toStrictEqual([{ limits: { ...terms, memoryMiB: 4096 } }, { limits: terms }]);
    } finally {
      server.close();
    }
  });

  it("保存前に上限の別更新を検知し、直した入力欄には古いエラーを残さない", async () => {
    const { externalChange, sent, server } = mockedLending();
    try {
      await openForm();
      await showMemoryError();
      externalChange();
      saveMemory("4");
      await screen.findAllByText("ほかの操作で更新されました。最新の状態を確認してください。");
      expect(screen.queryByText("1 以上の整数を入力してください。")).toBeNull();
      expect(sent).toHaveLength(0);
    } finally {
      server.close();
    }
  });

  it("元の値に直して保存すると古いエラーを消し、保存リクエストを送らない", async () => {
    const { sent, server } = mockedLending();
    try {
      await openForm();
      await showMemoryError();
      saveMemory("2");
      expect(screen.queryByText("1 以上の整数を入力してください。")).toBeNull();
      expect(sent).toHaveLength(0);
    } finally {
      server.close();
    }
  });

  it("元に戻す前に上限の別更新を検知したら上書きしない", async () => {
    const { externalChange, sent, server } = mockedLending();
    try {
      await openForm();
      saveMemory("4");
      const undo = await screen.findByRole("button", { name: "元に戻す" });
      externalChange();
      fireEvent.click(undo);
      await screen.findAllByText("ほかの操作で更新されました。最新の状態を確認してください。");
      expect(sent).toHaveLength(1);
    } finally {
      server.close();
    }
  });
});
