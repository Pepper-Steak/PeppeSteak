import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { Button } from "./Button.tsx";

const label = "作成";

describe("ボタン", () => {
  it("押すと onClick を呼ぶ", async () => {
    const onClick = vi.fn();
    render(<Button onClick={onClick}>{label}</Button>);
    await userEvent.click(screen.getByRole("button", { name: "作成" }));
    expect(onClick).toHaveBeenCalledExactlyOnceWith();
  });

  it("結果待ちのあいだは押しても何もせず、押せないことを読み上げに伝える", async () => {
    const onClick = vi.fn();
    render(
      <Button busy={true} onClick={onClick} variant="primary">
        {label}
      </Button>,
    );
    const button = screen.getByRole("button", { name: "作成" });
    await userEvent.click(button);
    expect(onClick).not.toHaveBeenCalled();
    expect(button.getAttribute("aria-busy")).toBe("true");
    expect(button.getAttribute("aria-disabled")).toBe("true");
  });

  it("送信のボタンでも、結果待ちのあいだは form を送らない", async () => {
    const onSubmit = vi.fn((event: SubmitEvent) => event.preventDefault());
    render(
      <form aria-label="作成">
        <Button busy={true} submit={true} variant="primary">
          {label}
        </Button>
      </form>,
    );
    screen.getByRole("form").addEventListener("submit", onSubmit);
    await userEvent.click(screen.getByRole("button", { name: "作成" }));
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it("送信のボタンは、結果待ちでなければ form を送る", async () => {
    const onSubmit = vi.fn((event: SubmitEvent) => event.preventDefault());
    render(
      <form aria-label="作成">
        <Button submit={true} variant="primary">
          {label}
        </Button>
      </form>,
    );
    screen.getByRole("form").addEventListener("submit", onSubmit);
    await userEvent.click(screen.getByRole("button", { name: "作成" }));
    expect(onSubmit).toHaveBeenCalledExactlyOnceWith(expect.objectContaining({ type: "submit" }));
  });
});
