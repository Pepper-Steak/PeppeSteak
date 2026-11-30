import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { a11yViolations } from "../testing/a11y.ts";
import { ChoiceGroup } from "./ChoiceGroup.tsx";

afterEach(cleanup);

const choices = [
  { badge: "おすすめ", body: "Web サイトや API を動かす。", title: "Web サービス", value: "web" },
  { body: "ビルドやテストを走らせる。", title: "作業用", value: "work" },
] as const;

describe("ChoiceGroup", () => {
  it("1つだけ選べるラジオボタンとして読ませ、用途の説明をつなぐ", async () => {
    const { container } = render(
      <ChoiceGroup choices={choices} legend="何に使いますか" onChange={vi.fn()} value="web" />,
    );
    const group = screen.getByRole("group", { name: "何に使いますか" });
    const web = screen.getByRole("radio", { name: "Web サービス おすすめ" });
    expect(group.contains(web)).toBe(true);
    expect(web).toHaveProperty("checked", true);
    expect(screen.getByRole("radio", { name: "作業用" })).toHaveProperty("checked", false);
    expect(screen.getByRole("radio", { name: "作業用" }).getAttribute("aria-describedby")).toBe(
      screen.getByText("ビルドやテストを走らせる。").id,
    );
    expect(await a11yViolations(container)).toStrictEqual([]);
  });

  it("カードを押すと、その値を渡す", async () => {
    const onChange = vi.fn();
    render(
      <ChoiceGroup choices={choices} legend="何に使いますか" onChange={onChange} value="web" />,
    );
    await userEvent.click(screen.getByText("ビルドやテストを走らせる。"));
    expect(onChange).toHaveBeenCalledWith("work");
  });
});
