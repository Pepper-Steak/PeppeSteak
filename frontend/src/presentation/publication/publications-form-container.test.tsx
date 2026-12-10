// biome-ignore-all lint/security/noSecrets: Fixed screen labels and test fixture values.
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Fixture } from "./publicationFormFixture.tsx";

describe("publication form review behavior", () => {
  it("shows the suffix and validates invalid names on blur and submit", () => {
    const register = vi.fn();
    render(<Fixture onRegister={register} />);
    const name = screen.getByRole<HTMLInputElement>("textbox", { name: "公開名" });
    expect(screen.getByText("公開名の後ろに .stg.example.test:8443 が付きます。")).toBeDefined();
    fireEvent.change(name, { target: { value: "My_Site" } });
    expect(screen.queryByRole("alert")).toBeNull();
    fireEvent.blur(name);
    expect(screen.getByRole("alert").textContent).toContain("英小文字");
    fireEvent.click(screen.getByRole("button", { name: "公開を登録" }));
    expect(register).not.toHaveBeenCalled();
  });

  it("fills a held name without submitting", () => {
    const register = vi.fn();
    render(<Fixture onRegister={register} />);
    const name = screen.getByRole<HTMLInputElement>("textbox", { name: "公開名" });
    fireEvent.change(name, { target: { value: "reserved-name" } });
    fireEvent.blur(name);
    fireEvent.click(screen.getByRole("button", { name: "held-test を再登録" }));
    expect(name.value).toBe("held-test");
    expect(register).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "公開を登録" }));
    expect(register).toHaveBeenCalledTimes(1);
  });

  it("opens and copies only canonical HTTPS URLs for ready valid names", async () => {
    const write = vi.spyOn(navigator.clipboard, "writeText").mockResolvedValue();
    render(<Fixture onRegister={vi.fn()} />);
    const link = screen.getByRole("link");
    expect(link.getAttribute("href")).toBe("https://test-publication.stg.example.test:8443");
    fireEvent.click(screen.getByRole("button", { name: "test-publication の URL をコピー" }));
    expect(write).toHaveBeenCalledWith(link.getAttribute("href"));
    await waitFor(() => expect(screen.getByText("URL をコピーしました。")).toBeDefined());
    write.mockRestore();
  });
});

describe("公開 URL のコピー", () => {
  it("公開ホストが未設定ならリンクやコピーを表示しない", () => {
    render(<Fixture host="" onRegister={vi.fn()} />);
    expect(screen.queryByRole("link")).toBeNull();
    expect(screen.queryByRole("button", { name: "test-publication の URL をコピー" })).toBeNull();
  });

  it("reports an unavailable clipboard rather than claiming the URL was copied", async () => {
    const write = vi
      .spyOn(navigator.clipboard, "writeText")
      .mockRejectedValue(new Error("not allowed"));
    render(<Fixture onRegister={vi.fn()} />);
    fireEvent.click(screen.getByRole("button", { name: "test-publication の URL をコピー" }));
    await waitFor(() =>
      expect(
        screen.getByText("コピーできませんでした。リンクから URL をコピーしてください。"),
      ).toBeDefined(),
    );
    write.mockRestore();
  });
});
