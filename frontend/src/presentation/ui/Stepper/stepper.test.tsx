import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { Stepper } from "./Stepper.tsx";

afterEach(cleanup);

describe("Stepper", () => {
  it("色に頼らず、段階ごとの状態を読み上げ、今の段階を示す", () => {
    render(
      <Stepper
        label="登録の進み具合"
        steps={[
          { label: "受け付け", state: "done" },
          { label: "証明書の発行", state: "now" },
          { label: "公開", state: "later" },
        ]}
      />,
    );
    const items = screen.getAllByRole("listitem");
    expect(items.map((item) => item.textContent)).toStrictEqual([
      "受け付け（完了）",
      "証明書の発行（進行中）",
      "公開（これから）",
    ]);
    expect(items.map((item) => item.getAttribute("aria-current") ?? undefined)).toStrictEqual([
      undefined,
      "step",
      undefined,
    ]);
  });
});
