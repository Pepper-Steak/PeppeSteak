// biome-ignore-all lint/security/noSecrets: Fixed labels for the view state expectations.
import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { PublicationsPresentational } from "./PublicationsPresentational.tsx";
import type { Props, PublicationList } from "./publicationProps.ts";

const props: Props = {
  busy: false,
  errors: {},
  fields: { instanceId: "", port: "", publicName: "" },
  heldNames: undefined,
  lending: "active",
  list: { status: "empty" },
  notice: undefined,
  onChange: vi.fn(),
  onRegister: vi.fn(),
  onRetry: vi.fn(),
  ownerLabel: undefined,
  progress: undefined,
  vmOptions: [],
};

const ready: PublicationList = {
  rows: [
    {
      id: "an-endpoint",
      name: "test-publication",
      onRemove: vi.fn(),
      status: "ready",
      target: "VM :8080",
    },
  ],
  status: "ready",
};

describe("publication view", () => {
  it("shows a loading state while fetching", () => {
    render(<PublicationsPresentational {...props} list={{ status: "loading" }} />);
    expect(screen.getByLabelText("公開サービスを読み込み中")).toBeDefined();
  });

  it("shows an empty message when nothing is published or held", () => {
    render(<PublicationsPresentational {...props} />);
    expect(screen.getByText("公開サービスはありません。")).toBeDefined();
  });

  it("lists held names with active rows and fills the form without submitting", () => {
    const onChange = vi.fn();
    const onRegister = vi.fn();
    render(
      <PublicationsPresentational
        {...props}
        heldNames={[{ name: "held-sample", releasedOn: "2026-10-16" }, { name: "held-no-date" }]}
        list={ready}
        onChange={onChange}
        onRegister={onRegister}
      />,
    );
    expect(screen.getByText("2026-10-16 に解除")).toBeDefined();
    expect(screen.getByText("held-no-date")).toBeDefined();
    expect(screen.getAllByText("保留中")).toHaveLength(2);
    fireEvent.click(screen.getByRole("button", { name: "held-sample を再登録" }));
    expect(onChange).toHaveBeenCalledWith("publicName", "held-sample");
    expect(onRegister).not.toHaveBeenCalled();
  });

  it("keeps held-only lists visible and blocks reuse when paused", () => {
    render(
      <PublicationsPresentational
        {...props}
        heldNames={[{ name: "held-sample" }]}
        lending="paused"
      />,
    );
    expect(screen.queryByText("公開サービスはありません。")).toBeNull();
    const reuse = screen.getByRole<HTMLButtonElement>("button", { name: "held-sample を再登録" });
    expect(reuse.disabled).toBe(true);
  });

  it("shows errors and offers retry", () => {
    render(
      <PublicationsPresentational {...props} list={{ message: "read failed", status: "error" }} />,
    );
    expect(screen.getByRole("alert").textContent).toContain("read failed");
    expect(screen.getByRole("button", { name: "もう一度読み込む" })).toBeDefined();
  });

  it("shows the target, availability and a removal control when ready", () => {
    render(<PublicationsPresentational {...props} list={ready} />);
    expect(screen.getByText("VM :8080")).toBeDefined();
    expect(screen.getByText("利用可能")).toBeDefined();
    expect(screen.getByRole("button", { name: "test-publication を解除する" })).toBeDefined();
  });
});
