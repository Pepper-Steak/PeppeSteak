import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok, personalLending } from "../../../testing/consoleFixtures.ts";
import { mockApiJson } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const path = "/console/borrower/vms/create";
const createRequest = "/borrowers/{borrowerId}/instances";
const unavailable = 503;
const conflict = 409;
const serverProblem = "サーバーで問題が起きました。";
const editedName = "retry-edited";
const firstTemplate = { id: "template-1", name: "Ubuntu" };
const chosenTemplate = { id: "template-2", name: "Debian" };
const firstSize = { cpuCores: 1, id: "size-1", memoryMiB: 512, name: "Small", storageGiB: 5 };
const chosenSize = { cpuCores: 2, id: "size-2", memoryMiB: 1024, name: "Medium", storageGiB: 10 };
const input: components["schemas"]["CreateInstanceRequest"] & {
  readonly keyLookupEnabled: boolean;
} = {
  keyLookupEnabled: true,
  name: "retry-example",
  sizeId: chosenSize.id,
  templateId: chosenTemplate.id,
};

const nameField = (): HTMLInputElement => screen.getByRole("textbox", { name: "VM の名前" });
const templateField = (): HTMLSelectElement =>
  screen.getByRole("combobox", { name: "Linux テンプレート" });
const sizeField = (): HTMLSelectElement => screen.getByRole("combobox", { name: "VM のサイズ" });

const openAndSubmit = async (): Promise<void> => {
  renderConsole(path);
  await screen.findByRole("textbox", { name: "VM の名前" });
  fireEvent.change(nameField(), { target: { value: input.name } });
  fireEvent.change(templateField(), { target: { value: input.templateId } });
  fireEvent.change(sizeField(), { target: { value: input.sizeId } });
  await userEvent.click(screen.getByRole("button", { name: "VM を作成" }));
};

const readForm = (): Pick<typeof input, "name" | "sizeId" | "templateId"> => ({
  name: nameField().value,
  sizeId: sizeField().value,
  templateId: templateField().value,
});

const setup = (
  status: typeof conflict | typeof unavailable,
  code: string,
): {
  readonly requests: Request[];
  readonly server: ReturnType<typeof listenConsole>;
} => {
  const requests: Request[] = [];
  const server = listenConsole(
    mockMe(),
    mockApiJson("get", "/borrowers/{borrowerId}/lending", ok, { body: personalLending }),
    mockApiJson("get", "/catalog/templates", ok, {
      body: { items: [firstTemplate, chosenTemplate] },
    }),
    mockApiJson("get", "/catalog/sizes", ok, { body: { items: [firstSize, chosenSize] } }),
    mockApiJson("post", createRequest, status, {
      body: { code, status, title: "Create rejected", type: "about:blank" },
      inspect: (request: Request): void => {
        requests.push(request.clone());
      },
    }),
  );
  return { requests, server };
};

const retry = async (message: string): Promise<void> => {
  await userEvent.click(screen.getByRole("button", { name: "再試行" }));
  await screen.findByText(message);
};

const readAttempts = async (
  requests: readonly Request[],
): Promise<{
  readonly bodies: unknown[];
  readonly distinctKeys: number;
  readonly keysPresent: boolean;
}> => {
  const keys = requests.map((request) => request.headers.get("Idempotency-Key") ?? "");
  const bodies = await Promise.all(
    requests.map((request: Request): Promise<unknown> => request.json()),
  );
  return {
    bodies,
    distinctKeys: new Set(keys).size,
    keysPresent: keys.every((key) => key.length > 0),
  };
};

describe("作成できなかった VM の再試行", () => {
  it.each([
    [
      "結果が不明な失敗では同じキーを使う",
      {
        status: unavailable,
        code: "internal",
        message: serverProblem,
        distinctKeys: 1,
      },
    ],
    [
      "確定した拒否では新しいキーを使う",
      {
        status: conflict,
        code: "lending.quota_exceeded",
        message: "貸出の上限に達しています。",
        distinctKeys: 2,
      },
    ],
  ] as const)("%s", async (_title, { status, code, message, distinctKeys }) => {
    const { requests, server } = setup(status, code);
    try {
      await openAndSubmit();
      await screen.findByText(message);
      expect(readForm()).toStrictEqual({
        name: input.name,
        sizeId: input.sizeId,
        templateId: input.templateId,
      });
      expect(requests).toHaveLength(1);
      await retry(message);
      expect(await readAttempts(requests)).toStrictEqual({
        bodies: [input, input],
        distinctKeys,
        keysPresent: true,
      });
    } finally {
      server.close();
    }
  });

  it("結果不明のあとに名前を変えると新しい内容とキーで送る", async () => {
    const { requests, server } = setup(unavailable, "internal");
    try {
      await openAndSubmit();
      await screen.findByText(serverProblem);
      expect(requests).toHaveLength(1);
      fireEvent.change(nameField(), { target: { value: editedName } });
      await userEvent.click(screen.getByRole("button", { name: "VM を作成" }));
      await screen.findByText(serverProblem);
      expect(await readAttempts(requests)).toStrictEqual({
        bodies: [input, { ...input, name: editedName }],
        distinctKeys: 2,
        keysPresent: true,
      });
    } finally {
      server.close();
    }
  });
});
