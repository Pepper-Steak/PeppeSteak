// biome-ignore-all lint/security/noSecrets: テスト中に生成した公開鍵と合成の秘密鍵文言を使う。

import { Buffer } from "node:buffer";
import { generateKeyPair, type KeyObject } from "node:crypto";
import type { Locator, Page, TestInfo } from "@playwright/test";
import { expect, test as it } from "@playwright/test";
import { login, originOf } from "../fixtures/session.ts";

const emptyListMessage = "登録済みの鍵はありません";
const unsupportedTypeMessage = "Ed25519 の公開鍵を入力してください。";
const malformedMessage = "公開鍵の内容を確認してください。";
const privateKeyMessage = "秘密鍵ではなく公開鍵を入力してください。";
const fingerprintPattern = /^SHA256:/u;
const nextVmPattern = /次は VM を作成してください/u;
const borrowerKeysPath = /\/console\/borrower\/keys$/u;
const sshFieldLengthBytes = 4;
const ed25519KeyBytes = 32;
const ed25519KeyOffset = -ed25519KeyBytes;
const signBit = 0x80;
const rsaModulusBits = 2048;

type KeyCallback = (error: Error | null, publicKey: KeyObject) => void;
type GeneratePublicKey = (callback: KeyCallback) => void;

const keyPairPromise = (generate: GeneratePublicKey): Promise<KeyObject> =>
  new Promise((resolve, reject) => {
    generate((error, publicKey) => {
      if (error !== null) {
        reject(error);
        return;
      }
      resolve(publicKey);
    });
  });

const sshString = (value: Buffer): Buffer => {
  const length = Buffer.alloc(sshFieldLengthBytes);
  length.writeUInt32BE(value.length);
  return Buffer.concat([length, value]);
};

const ed25519PublicKeyBlob = async (): Promise<string> => {
  const publicKey = await keyPairPromise((callback) => generateKeyPair("ed25519", {}, callback));
  const der = Buffer.from(publicKey.export({ format: "der", type: "spki" }));
  const keyBlob = Buffer.concat([
    sshString(Buffer.from("ssh-ed25519")),
    sshString(der.subarray(ed25519KeyOffset)),
  ]);
  return `ssh-ed25519 ${keyBlob.toString("base64")} e2e-console`;
};

const positiveMpint = (value: Buffer): Buffer => {
  const firstNonZero = value.findIndex((byte) => byte !== 0);
  const significant = value.subarray(Math.max(firstNonZero, 0));
  if (significant[0] !== undefined && significant[0] >= signBit) {
    return Buffer.concat([Buffer.from([0]), significant]);
  }
  return significant;
};

const rsaPublicKeyBlob = async (): Promise<string> => {
  const publicKey = await keyPairPromise((callback) =>
    generateKeyPair("rsa", { modulusLength: rsaModulusBits }, callback),
  );
  const jwk = publicKey.export({ format: "jwk" });
  if (jwk.e === undefined || jwk.n === undefined) {
    throw new Error("RSA public key did not contain its public parameters");
  }
  const keyBlob = Buffer.concat([
    sshString(Buffer.from("ssh-rsa")),
    sshString(positiveMpint(Buffer.from(jwk.e, "base64url"))),
    sshString(positiveMpint(Buffer.from(jwk.n, "base64url"))),
  ]);
  return `ssh-rsa ${keyBlob.toString("base64")} e2e-console`;
};

const openSshKeyPage = async (page: Page, testInfo: TestInfo): Promise<void> => {
  await login(page.request, "dev-bob", originOf(testInfo.project.use.baseURL));
  await page.goto("/console/borrower/keys");
  await expect(page.getByRole("heading", { name: "接続の鍵" })).toBeVisible();
  await expect(page.getByText(emptyListMessage)).toBeVisible();
};

interface KeyForm {
  readonly page: Page;
  readonly name: Locator;
  readonly publicKey: Locator;
  readonly register: Locator;
}

const keyForm = (page: Page): KeyForm => ({
  name: page.getByRole("textbox", { name: "名前" }),
  page,
  publicKey: page.getByRole("textbox", { name: "公開鍵" }),
  register: page.getByRole("button", { name: "鍵を登録" }),
});

const rejectKey = async (form: KeyForm, value: string, message: string): Promise<void> => {
  await form.publicKey.fill(value);
  await form.register.click();
  await expect(form.page.getByText(message)).toBeVisible();
};

const rejectUnsupportedKey = async (form: KeyForm): Promise<void> => {
  await rejectKey(form, await rsaPublicKeyBlob(), unsupportedTypeMessage);
  await expect(form.page.getByText(emptyListMessage)).toBeVisible();
};

const rejectMalformedKey = async (form: KeyForm): Promise<void> => {
  await rejectKey(form, "これは公開鍵ではありません", malformedMessage);
};

const rejectPrivateKey = async (form: KeyForm): Promise<void> => {
  const syntheticPrivateKey =
    "-----BEGIN OPENSSH PRIVATE KEY-----\n合成テスト文字列\n-----END OPENSSH PRIVATE KEY-----";
  await rejectKey(form, syntheticPrivateKey, privateKeyMessage);
  await expect(form.page.getByText(emptyListMessage)).toBeVisible();
};

const rejectInvalidKeys = async (form: KeyForm): Promise<void> => {
  await rejectUnsupportedKey(form);
  await rejectMalformedKey(form);
  await rejectPrivateKey(form);
};

const registerValidKey = async (form: KeyForm): Promise<void> => {
  const validPublicKey = await ed25519PublicKeyBlob();
  await form.page.getByLabel("公開鍵ファイル").setInputFiles({
    buffer: Buffer.from(`${validPublicKey}\n`),
    mimeType: "text/plain",
    name: "id_ed25519.pub",
  });
  await expect(form.publicKey).toHaveValue(validPublicKey);
  await form.register.click();
  await expect(form.page.getByText(fingerprintPattern)).toBeVisible();
  await expect(form.page.getByText(nextVmPattern)).toBeVisible();
};

const cleanUpRegisteredKey = async (page: Page): Promise<void> => {
  const deleteButton = page.getByRole("button", { name: "e2e-console を削除" });
  if (await deleteButton.isVisible()) {
    await deleteButton.click();
    const confirmButton = page.getByRole("button", { name: "削除する" });
    if (await confirmButton.isVisible()) {
      await confirmButton.click();
    }
  }
};

const deleteRegisteredKey = async (page: Page): Promise<void> => {
  await page.getByRole("button", { name: "e2e-console を削除" }).click();
  await expect(page.getByRole("heading", { name: "「e2e-console」を削除しますか" })).toBeVisible();
  await page.getByRole("button", { name: "削除する" }).click();
  await expect(page.getByText(emptyListMessage)).toBeVisible();
};

it.describe("接続の鍵の画面", () => {
  it("鍵の形式を確認してから実Backendで登録・一覧・削除する", async ({ page }, testInfo) => {
    await openSshKeyPage(page, testInfo);
    await expect(page).toHaveURL(borrowerKeysPath);
    const form = keyForm(page);
    try {
      await form.name.fill("e2e-console");
      await rejectInvalidKeys(form);
      await registerValidKey(form);
      await deleteRegisteredKey(page);
    } finally {
      await cleanUpRegisteredKey(page);
    }
  });
});
