import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { a11yViolations } from "../testing/a11y.ts";
import { InfoTip, Term } from "./InfoTip.tsx";

afterEach(cleanup);

const tip = "公開の名前";
const body = "本文";
const term = "公開名";

describe("InfoTip", () => {
  it("押すと説明が出て、Esc で閉じる", async () => {
    const { container } = render(<InfoTip label="公開名とは" tip={tip} />);
    const button = screen.getByRole("button", { name: "公開名とは" });
    const bubble = screen.getByRole("tooltip", { hidden: true });
    expect(bubble.hidden).toBe(true);
    await userEvent.click(button);
    expect(bubble.hidden).toBe(false);
    expect(button.getAttribute("aria-describedby")).toBe(bubble.id);
    await userEvent.keyboard("{Escape}");
    expect(bubble.hidden).toBe(true);
    expect(await a11yViolations(container)).toStrictEqual([]);
  });

  it("キーボードで選ぶと説明が出て、離れると閉じる", async () => {
    render(<InfoTip label="公開名とは" tip={tip} />);
    await userEvent.tab();
    expect(screen.getByRole("tooltip").textContent).toBe(tip);
    await userEvent.tab();
    expect(screen.queryByRole("tooltip")).toBeNull();
  });

  it("フォーカスがある間はマウスが離れても説明を表示する", async () => {
    render(<InfoTip label="公開名とは" tip={tip} />);
    const user = userEvent.setup();
    const button = screen.getByRole("button", { name: "公開名とは" });
    await user.tab();
    await user.hover(button);
    await user.unhover(button);
    expect(document.activeElement).toBe(button);
    expect(screen.getByRole("tooltip").textContent).toBe(tip);
    await user.keyboard("{Escape}");
    expect(screen.queryByRole("tooltip")).toBeNull();
  });

  it("外側を押すと閉じる", async () => {
    render(
      <>
        <InfoTip label="公開名とは" tip={tip} />
        <p>{body}</p>
      </>,
    );
    await userEvent.click(screen.getByRole("button", { name: "公開名とは" }));
    await userEvent.click(screen.getByText(body));
    expect(screen.queryByRole("tooltip")).toBeNull();
  });
});

describe("Term", () => {
  it("用語の名前に説明の文を混ぜない", async () => {
    render(<Term tip={tip}>{term}</Term>);
    await userEvent.click(screen.getByRole("button", { name: term }));
    expect(screen.getByRole("tooltip").textContent).toBe(tip);
  });
});
