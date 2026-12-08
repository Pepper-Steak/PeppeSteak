import { render, screen } from "@testing-library/react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { describe, expect, it } from "vitest";
import { IntroductionPresentational } from "./IntroductionPresentational.tsx";

describe("紹介画面", () => {
  it("製品の紹介とログインへの入口を表示する", () => {
    const router = createMemoryRouter(
      [{ element: <IntroductionPresentational loginTo="/login" />, path: "/intro" }],
      { initialEntries: ["/intro"] },
    );
    render(<RouterProvider router={router} />);
    expect(screen.getByRole("heading", { level: 1, name: "PeppeSteak の紹介" })).toBeDefined();
    expect(screen.getByRole("link", { name: "ログイン" }).getAttribute("href")).toBe("/login");
  });
});
