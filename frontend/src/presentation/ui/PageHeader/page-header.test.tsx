import { cleanup, render, screen } from "@testing-library/react";
import { createMemoryRouter, RouterProvider } from "react-router";
import { afterEach, describe, expect, it } from "vitest";
import { PageHeader } from "./PageHeader.tsx";

afterEach(cleanup);

describe("PageHeader", () => {
  it("戻り先と持ち主は、渡したときだけ出す", () => {
    const { unmount } = render(
      <RouterProvider
        router={createMemoryRouter([
          {
            element: (
              <PageHeader back={{ label: "VM の一覧", to: "/vms" }} owner="team-a" title="web-01" />
            ),
            path: "/",
          },
        ])}
      />,
    );
    expect(screen.getByRole("heading", { level: 1, name: "web-01" })).toBeDefined();
    expect(screen.getByRole("link", { name: "VM の一覧" }).getAttribute("href")).toBe("/vms");
    expect(screen.getByText("team-a")).toBeDefined();
    unmount();
    render(
      <RouterProvider
        router={createMemoryRouter([{ element: <PageHeader title="web-01" />, path: "/" }])}
      />,
    );
    expect(screen.queryByRole("link")).toBeNull();
  });
});
