import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { a11yViolations } from "../testing/a11y.ts";
import { UsageBar } from "./UsageBar.tsx";

afterEach(cleanup);

describe("UsageBar", () => {
  it("使用量を meter で表し、「使用 / 上限」を読み上げる", async () => {
    const { container } = render(<UsageBar label="CPU" limit={8} unit="コア" used={6} />);
    const meter = screen.getByRole("meter", { name: "CPU" });
    expect(meter.getAttribute("aria-valuetext")).toBe("6 / 8 コア");
    expect(meter.getAttribute("max")).toBe("8");
    expect(container.querySelector(".ps-usage")?.getAttribute("data-full")).toBe("false");
    expect(await a11yViolations(container)).toStrictEqual([]);
  });

  it("上限に達すると注意の色にする", () => {
    const { container } = render(<UsageBar label="メモリ" limit={16} unit="GB" used={16} />);
    expect(container.querySelector(".ps-usage")?.getAttribute("data-full")).toBe("true");
  });

  it("上限が 0 でも最大値は 0 より大きく保ち、満杯として出す", () => {
    render(<UsageBar label="GPU" limit={0} unit="枚" used={0} />);
    const meter = screen.getByRole("meter", { name: "GPU" });
    expect(meter.getAttribute("max")).toBe("1");
    expect(meter.getAttribute("aria-valuetext")).toBe("0 / 0 枚");
  });
});
