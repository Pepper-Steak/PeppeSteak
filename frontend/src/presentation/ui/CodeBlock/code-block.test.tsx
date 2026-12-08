// biome-ignore-all lint/security/noSecrets: 日本語のテスト名だけを使う。
import { render } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { CodeBlock } from "./CodeBlock.tsx";

describe("コードブロック", () => {
  it("改行を保ったまま pre 要素に表示する", () => {
    const value = "Host web-01\n  HostName 192.0.2.10\n  User ubuntu";
    const { container } = render(<CodeBlock value={value} />);
    const pre = container.querySelector("pre");

    expect(pre?.textContent).toBe(value);
    expect(pre?.className).toBe("ps-code-block");
  });
});
