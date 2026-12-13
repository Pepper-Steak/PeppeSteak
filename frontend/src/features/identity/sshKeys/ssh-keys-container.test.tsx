// biome-ignore-all lint/security/noSecrets: 合成の API 応答とテスト用の公開鍵文字列を使う。
import { fireEvent, screen } from "@testing-library/react";
import { type HttpHandler, HttpResponse, http } from "msw/http";
import { describe, expect, it } from "vitest";
import type { components } from "../../../api/schema.gen.ts";
import { listenConsole, mockMe, ok } from "../../../testing/consoleFixtures.ts";
import { mockApiJson, mockApiOrigin } from "../../../testing/mockApi.ts";
import { renderConsole } from "../../../testing/renderApiContainer.tsx";

const created = 201;
const noContent = 204;
const notFound = 404;
const conflict = 409;
const unprocessable = 422;
const invalidNameLength = 65;
const sshKeysUrl = `${mockApiOrigin}/api/v1/ssh-keys`;
const nextVmPattern = /次は VM を作成してください/u;

const publicKeyFailures = [
  {
    code: "ssh_key.unsupported_type",
    field: "publicKey",
    label: "公開鍵",
    message: "Ed25519 の公開鍵を入力してください。",
    status: unprocessable,
  },
  {
    code: "ssh_key.malformed",
    field: "publicKey",
    label: "公開鍵",
    message: "公開鍵の内容を確認してください。",
    status: unprocessable,
  },
  {
    code: "ssh_key.private_key",
    field: "publicKey",
    label: "公開鍵",
    message: "秘密鍵ではなく公開鍵を入力してください。",
    status: unprocessable,
  },
] as const;

const nameFailure = {
  code: "ssh_key.invalid_name",
  field: "name",
  label: "名前",
  message: "鍵の名前を1〜64文字で入力してください。",
  status: unprocessable,
} as const;

const generalFailures = [
  {
    code: "ssh_key.already_registered",
    message: "この公開鍵はすでに登録されています。",
    status: conflict,
  },
  {
    code: "ssh_key.limit_reached",
    message: "登録できる公開鍵の上限に達しています。",
    status: conflict,
  },
] as const;

type Key = components["schemas"]["SSHKey"];
type RegisterFailure = (typeof publicKeyFailures)[number] | typeof nameFailure;
type GeneralFailure = (typeof generalFailures)[number];

const key: Key = {
  createdAt: "2026-12-01T00:00:00Z",
  fingerprint: "SHA256:example-fingerprint",
  id: "ssh-key-1",
  name: "desktop",
};

const listKeyResponse = (
  item: Key | undefined,
): HttpResponse<{ readonly items: readonly Key[] }> => {
  let items: readonly Key[] = [];
  if (item !== undefined) {
    items = [item];
  }
  return HttpResponse.json({ items });
};

const withConsoleServer = async (
  handlers: readonly HttpHandler[],
  action: () => Promise<void>,
): Promise<void> => {
  const server = listenConsole(mockMe(), ...handlers);
  try {
    await action();
  } finally {
    server.close();
  }
};

interface LifecycleState {
  storedKey: Key | undefined;
  postedBody: unknown;
  deletedKeyId: string | undefined;
}

const lifecycleHandlers = (state: LifecycleState): readonly HttpHandler[] => [
  http.get(sshKeysUrl, () => listKeyResponse(state.storedKey)),
  http.post(sshKeysUrl, async ({ request }) => {
    state.postedBody = await request.json();
    state.storedKey = key;
    return HttpResponse.json(key, { status: created });
  }),
  http.delete<{ sshKeyId: string }>(`${sshKeysUrl}/:sshKeyId`, ({ params }) => {
    state.deletedKeyId = params.sshKeyId;
    state.storedKey = undefined;
    return new HttpResponse(undefined, { status: noContent });
  }),
];

const fillRegistration = (nameValue: string, publicKeyValue: string): void => {
  fireEvent.change(screen.getByLabelText("名前"), { target: { value: nameValue } });
  fireEvent.change(screen.getByLabelText("公開鍵"), { target: { value: publicKeyValue } });
};

const submitFailure = async (message: string, nameValue: string): Promise<void> => {
  renderConsole("/console/borrower/keys");
  await screen.findByRole("heading", { level: 1 });
  fillRegistration(nameValue, "invalid test input");
  fireEvent.click(screen.getByRole("button", { name: "鍵を登録" }));
  await screen.findByText(message);
};

const failureProblem = (
  failure: RegisterFailure | GeneralFailure,
  errors: readonly { readonly code: string; readonly field: string }[] | undefined,
): components["schemas"]["Problem"] => {
  const problem: components["schemas"]["Problem"] = {
    code: failure.code,
    status: failure.status,
    title: "Request failed",
    type: "about:blank",
  };
  if (errors === undefined) {
    return problem;
  }
  return { ...problem, errors: errors.map(({ code, field }) => ({ code, field })) };
};

const fieldFailureHandlers = (
  failure: RegisterFailure,
  count: { value: number },
): readonly HttpHandler[] => [
  mockApiJson("get", "/ssh-keys", ok, { body: { items: [] } }),
  mockApiJson("post", "/ssh-keys", failure.status, {
    body: failureProblem(failure, [{ code: failure.code, field: failure.field }]),
    inspect: (): void => {
      count.value += 1;
    },
  }),
];

const generalFailureHandlers = (
  failure: GeneralFailure,
  count: { value: number },
): readonly HttpHandler[] => [
  mockApiJson("get", "/ssh-keys", ok, { body: { items: [] } }),
  mockApiJson("post", "/ssh-keys", failure.status, {
    body: failureProblem(failure, undefined),
    inspect: (): void => {
      count.value += 1;
    },
  }),
];

const registerLifecycleKey = async (): Promise<void> => {
  renderConsole("/console/borrower/keys");
  await screen.findByRole("heading", { level: 1 });
  fillRegistration("desktop", "ssh-ed25519 AAAA test-key");
  fireEvent.click(screen.getByRole("button", { name: "鍵を登録" }));
  await screen.findByText("SHA256:example-fingerprint");
};

const deleteLifecycleKey = async (): Promise<void> => {
  fireEvent.click(screen.getByRole("button", { name: "desktop を削除" }));
  fireEvent.click(screen.getByRole("button", { name: "削除する" }));
  await screen.findByText("登録済みの鍵はありません");
};

const invalidNameValue = (failure: RegisterFailure): string => {
  if (failure.field === "name") {
    return "a".repeat(invalidNameLength);
  }
  return "desktop";
};

describe("接続の鍵の API コンテナ", () => {
  it("鍵を登録して一覧へ反映し、削除後に空の状態へ戻す", async () => {
    const state: LifecycleState = {
      deletedKeyId: undefined,
      postedBody: undefined,
      storedKey: undefined,
    };
    await withConsoleServer(lifecycleHandlers(state), async () => {
      await registerLifecycleKey();
      expect(screen.getByText(nextVmPattern)).toBeDefined();
      expect(state.postedBody).toStrictEqual({
        name: "desktop",
        publicKey: "ssh-ed25519 AAAA test-key",
      });
      await deleteLifecycleKey();
      expect(screen.getByText("登録済みの鍵はありません")).toBeDefined();
    });
    expect(state.deletedKeyId).toBe(key.id);
  });

  it.each(publicKeyFailures)("$code の理由を公開鍵欄に表示する", async (failure) => {
    const count = { value: 0 };
    await withConsoleServer(fieldFailureHandlers(failure, count), async () => {
      await submitFailure(failure.message, "desktop");
      const input = screen.getByLabelText(failure.label);
      expect(input.getAttribute("aria-invalid")).toBe("true");
      expect(document.activeElement).toBe(input);
      expect(count.value).toBe(1);
    });
    expect(screen.getByText(failure.message)).toBeDefined();
  });
});

describe("接続の鍵の入力エラー", () => {
  it("名前の入力エラーを名前欄に表示する", async () => {
    const count = { value: 0 };
    await withConsoleServer(fieldFailureHandlers(nameFailure, count), async () => {
      await submitFailure(nameFailure.message, invalidNameValue(nameFailure));
      const input = screen.getByLabelText(nameFailure.label);
      expect(input.getAttribute("aria-invalid")).toBe("true");
      expect(document.activeElement).toBe(input);
      expect(count.value).toBe(1);
      expect(screen.getByText(nameFailure.message)).toBeDefined();
    });
  });

  it.each(generalFailures)("$code の理由を画面に表示する", async (failure) => {
    const count = { value: 0 };
    await withConsoleServer(generalFailureHandlers(failure, count), async () => {
      renderConsole("/console/borrower/keys");
      await screen.findByRole("heading", { level: 1 });
      fillRegistration("desktop", "ssh-ed25519 AAAA test-key");
      fireEvent.click(screen.getByRole("button", { name: "鍵を登録" }));
      expect(await screen.findByText(failure.message)).toBeDefined();
      expect(count.value).toBe(1);
    });
  });
});

describe("接続の鍵の一覧と削除", () => {
  it("一覧の一時的な失敗から再読み込みできる", async () => {
    let canReload = false;
    const server = listenConsole(
      mockMe(),
      http.get(sshKeysUrl, () => {
        if (!canReload) {
          return HttpResponse.json(
            { code: "internal", status: 503, title: "Unavailable", type: "about:blank" },
            { headers: { "Content-Type": "application/problem+json" }, status: 503 },
          );
        }
        return listKeyResponse(undefined);
      }),
    );
    try {
      renderConsole("/console/borrower/keys");
      expect(await screen.findByText("サーバーで問題が起きました。")).toBeDefined();
      canReload = true;
      fireEvent.click(screen.getByRole("button", { name: "もう一度読み込む" }));
      expect(await screen.findByText("登録済みの鍵はありません")).toBeDefined();
    } finally {
      server.close();
    }
  });

  it("削除の not-found 理由を表示し、一覧を残す", async () => {
    const handlers = [
      mockApiJson("get", "/ssh-keys", ok, { body: { items: [key] } }),
      mockApiJson("delete", "/ssh-keys/{sshKeyId}", notFound, {
        body: {
          code: "ssh_key.not_found",
          status: notFound,
          title: "Not found",
          type: "about:blank",
        },
      }),
    ];
    await withConsoleServer(handlers, async () => {
      renderConsole("/console/borrower/keys");
      expect(await screen.findByText("SHA256:example-fingerprint")).toBeDefined();
      fireEvent.click(screen.getByRole("button", { name: "desktop を削除" }));
      fireEvent.click(screen.getByRole("button", { name: "削除する" }));
      expect(await screen.findByText("指定した公開鍵が見つかりません。")).toBeDefined();
      expect(screen.getByText("SHA256:example-fingerprint")).toBeDefined();
    });
  });
});
