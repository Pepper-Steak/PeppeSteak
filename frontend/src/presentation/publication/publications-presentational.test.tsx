// biome-ignore-all lint/security/noSecrets: Fixed labels for the view state expectations.
import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { PublicationsPresentational } from "./PublicationsPresentational.tsx";
import type { Props, PublicationList } from "./publicationProps.ts";

const props: Props = {
  busy: false,
  errors: {},
  fields: { instanceId: "", port: "", publicName: "" },
  heldNames: ["held-sample"],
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

  it("shows an empty message and any held names", () => {
    render(<PublicationsPresentational {...props} />);
    expect(screen.getByText("公開サービスはありません。")).toBeDefined();
    expect(screen.getByText("held-sample")).toBeDefined();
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
