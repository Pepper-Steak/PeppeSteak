import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Section } from "./Card.tsx";

const regionName = /^Web で公開\s*（Publication）$/u;

describe("見出し付きのまとまり", () => {
  it("まとまりの名前を見出しにつなぎ、技術名も含める", () => {
    render(
      <Section description="ここに並びます。" techName="Publication" title="Web で公開">
        {undefined}
      </Section>,
    );
    const heading = screen.getByRole("heading", { level: 2 });
    const region = screen.getByRole("region", { name: regionName });
    expect(region.getAttribute("aria-labelledby")).toBe(heading.id);
    expect(screen.getByText("ここに並びます。")).toBeDefined();
  });
});
