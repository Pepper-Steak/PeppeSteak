// biome-ignore-all lint/security/noSecrets: テスト用の公開鍵文字列を使う。
import { fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { describe, expect, it, vi } from "vitest";
import type { SshKey } from "../../../application/identity/sshKeys.ts";
import { SshKeysPresentational } from "./SshKeysPresentational.tsx";
import type { SshKeysPresentationalProps } from "./sshKeysTypes.ts";

const sshEd25519Pattern = /ssh-ed25519/u;
const nextVmPattern = /次は VM を作成してください/u;
const deleteImpactText =
  "SSH 公開鍵「desktop」（SHA256:example-fingerprint）。この鍵を使う VM へ接続できなくなります。";
const generationGuideItemCount = 6;
const key: SshKey = {
  createdAt: "2026-12-01T00:00:00Z",
  fingerprint: "SHA256:example-fingerprint",
  id: "ssh-key-1",
  name: "desktop",
};

const createProps = (): SshKeysPresentationalProps => ({
  deletion: { status: "idle" },
  form: {
    fileName: undefined,
    name: "",
    nameError: undefined,
    onFileSelected: vi.fn(),
    onNameChange: vi.fn(),
    onPublicKeyChange: vi.fn(),
    onRegister: vi.fn(),
    publicKey: "",
    publicKeyError: undefined,
    registering: false,
  },
  list: { status: "loading" },
  onCancelDelete: vi.fn(),
  onConfirmDelete: vi.fn(),
  onDelete: vi.fn(),
  onRetryDelete: vi.fn(),
  onUndoRegistration: vi.fn(),
  ownerName: "個人（Alice）",
  registerError: undefined,
  registered: undefined,
});

const generationGuideContent = (): readonly HTMLElement[] => [
  ...screen.getAllByText(sshEd25519Pattern),
  screen.getByText("macOS・Linux"),
  screen.getByText("Windows PowerShell"),
  screen.getByText("cat ~/.ssh/id_ed25519.pub"),
  screen.getByText("Get-Content $env:USERPROFILE\\.ssh\\id_ed25519.pub"),
];

describe("接続の鍵の画面", () => {
  it("一覧の読み込み中を表示する", () => {
    render(<SshKeysPresentational {...createProps()} />);

    expect(screen.getByRole("status", { name: "登録済みの鍵を読み込み中" })).toBeDefined();
  });

  it("登録済みの鍵がない状態を表示する", () => {
    render(<SshKeysPresentational {...createProps()} list={{ status: "empty" }} />);

    expect(screen.getByText("登録済みの鍵はありません")).toBeDefined();
    expect(screen.getByText("公開鍵を登録すると、VM への接続に使えます。")).toBeDefined();
  });

  it("一覧の失敗と再読み込みを表示する", () => {
    const props = createProps();
    const onRetry = vi.fn();
    render(
      <SshKeysPresentational
        {...props}
        list={{ message: "接続を確認してください。", onRetry, status: "error" }}
      />,
    );

    expect(screen.getByText("接続を確認してください。")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "もう一度読み込む" }));
    expect(onRetry).toHaveBeenCalledExactlyOnceWith();
  });
});

describe("接続の鍵の一覧と登録", () => {
  it("一覧で名前と fingerprint を表示し、確認を開く", () => {
    const props = createProps();
    render(
      <SshKeysPresentational
        {...props}
        list={{ deletingKeyId: undefined, keys: [key], status: "ready" }}
      />,
    );

    expect(screen.getByText("desktop")).toBeDefined();
    expect(screen.getByText("SHA256:example-fingerprint")).toBeDefined();
    expect(screen.getByText("削除")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "desktop を削除" }));
    expect(props.onDelete).toHaveBeenCalledExactlyOnceWith(key);
  });

  it("削除確認に鍵の fingerprint と持ち主を表示する", () => {
    const props = createProps();
    render(
      <SshKeysPresentational
        {...props}
        deletion={{ key, status: "confirming" }}
        list={{ deletingKeyId: undefined, keys: [key], status: "ready" }}
      />,
    );

    expect(screen.getByRole("region", { name: "「desktop」を削除しますか" })).toBeDefined();
    expect(screen.getByText(deleteImpactText)).toBeDefined();
    expect(screen.getByText("個人（Alice）")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "やめる" }));
    expect(props.onCancelDelete).toHaveBeenCalledExactlyOnceWith();
  });

  it("登録欄とOSごとの鍵の作り方を表示し、.pub ファイルを渡す", () => {
    const props = createProps();
    render(<SshKeysPresentational {...props} />);

    expect(screen.getByRole("button", { name: "鍵を登録" }).hasAttribute("disabled")).toBe(false);
    expect(generationGuideContent()).toHaveLength(generationGuideItemCount);
    const file = new File(["ssh-ed25519 AAAA"], "id_ed25519.pub", { type: "text/plain" });
    fireEvent.change(screen.getByLabelText("公開鍵ファイル"), { target: { files: [file] } });
    expect(props.form.onFileSelected).toHaveBeenCalledExactlyOnceWith(file);
  });
});

describe("接続の鍵の登録結果", () => {
  it("登録成功の後に接続方法と VM 画面への移動先を案内する", () => {
    render(
      <MemoryRouter>
        <SshKeysPresentational {...createProps()} registered={key} />
      </MemoryRouter>,
    );

    expect(screen.getByText("登録した鍵は、VM への接続に使えます。")).toBeDefined();
    expect(screen.getByText(nextVmPattern)).toBeDefined();
    expect(screen.getByRole("link", { name: "VM の画面へ" })).toBeDefined();
    expect(screen.getByText("持ち主: 個人（Alice）")).toBeDefined();
  });
});
