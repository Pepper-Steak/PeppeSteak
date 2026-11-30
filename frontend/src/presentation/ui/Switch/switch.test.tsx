import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Switch } from "./Switch.tsx";

afterEach(cleanup);

const labelPattern = /鍵の照会/u;

describe("Switch", () => {
  it("押すと反対の状態を渡す", async () => {
    const onChange = vi.fn();
    render(<Switch checked={false} label="鍵の照会" onChange={onChange} />);
    const control = screen.getByRole("switch", { name: labelPattern });
    expect(control.getAttribute("aria-checked")).toBe("false");
    await userEvent.click(control);
    expect(onChange).toHaveBeenCalledWith(true);
  });
});
