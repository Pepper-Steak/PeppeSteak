import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Field } from "./Field.tsx";
import { TextInput } from "./TextInput.tsx";

afterEach(cleanup);

const describedTexts = (element: HTMLElement): (string | null | undefined)[] =>
  (element.getAttribute("aria-describedby") ?? "")
    .split(" ")
    .map((id) => document.querySelector(`#${CSS.escape(id)}`)?.textContent);

describe("Field", () => {
  it("ラベル・説明・エラーを入力欄につなぐ", () => {
    render(
      <Field error="形式が違います。" hint="半角の英数字。" label="VM の名前">
        <TextInput onChange={vi.fn()} value="" />
      </Field>,
    );
    const input = screen.getByLabelText("VM の名前");
    expect(input.getAttribute("aria-invalid")).toBe("true");
    expect(describedTexts(input)).toStrictEqual(["半角の英数字。", "形式が違います。"]);
  });

  it("エラーは出たときに読み上げ、良い知らせは控えめに読み上げる", () => {
    const { rerender } = render(
      <Field error="形式が違います。" label="公開鍵">
        <TextInput onChange={vi.fn()} value="" />
      </Field>,
    );
    expect(screen.getByRole("alert").textContent).toBe("形式が違います。");
    const status = screen.getByRole("status");
    expect(status.textContent).toBe("");
    rerender(
      <Field label="公開鍵" ok="鍵の形式を確認しました">
        <TextInput onChange={vi.fn()} value="" />
      </Field>,
    );
    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.getByRole("status")).toBe(status);
    expect(status.textContent).toBe("鍵の形式を確認しました");
    expect(screen.getByLabelText("公開鍵").getAttribute("aria-invalid")).toBe("false");
  });

  it("必須は読み上げに伝え、ブラウザの検証には任せない", () => {
    render(
      <Field label="VM の名前">
        <TextInput onChange={vi.fn()} required={true} value="" />
      </Field>,
    );
    const input = screen.getByLabelText("VM の名前");
    expect(input.getAttribute("aria-required")).toBe("true");
    expect(input.hasAttribute("required")).toBe(false);
  });

  it("鍵などの値では、綴りの確認と自動の大文字化を止める", () => {
    render(
      <Field label="公開名">
        <TextInput mono={true} onChange={vi.fn()} value="" />
      </Field>,
    );
    const input = screen.getByLabelText("公開名");
    expect(input.getAttribute("spellcheck")).toBe("false");
    expect(input.getAttribute("autocapitalize")).toBe("off");
  });

  it("Field の外に置いた入力欄は、ラベルが無いので描画を止める", () => {
    const silence = vi.spyOn(console, "error").mockImplementation(vi.fn());
    expect(() => render(<TextInput onChange={vi.fn()} value="" />)).toThrow("Field の中");
    silence.mockRestore();
  });
});
