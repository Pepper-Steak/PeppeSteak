import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ListState, type ListStatus } from "./ListState.tsx";

afterEach(cleanup);

const row = "web-01";

const renderList = (status: ListStatus, onRetry = vi.fn()): void => {
  render(
    <ListState
      empty={{ body: "VM を作ると、ここに並びます。", title: "まだ VM はありません" }}
      error={{ message: "読み込みに失敗しました", onRetry }}
      loadingLabel="VM の一覧を読み込んでいます"
      status={status}
    >
      <p>{row}</p>
    </ListState>,
  );
};

describe("ListState", () => {
  it("読み込み中は行の形の仮表示を出し、読み上げに伝える", () => {
    renderList("loading");
    const status = screen.getByRole("status", { name: "VM の一覧を読み込んでいます" });
    expect(status.getAttribute("aria-busy")).toBe("true");
    expect(screen.queryByText("web-01")).toBeNull();
  });

  it("0件は、何も無いことと次にやることを出す", () => {
    renderList("empty");
    expect(screen.getByText("まだ VM はありません")).toBeDefined();
    expect(screen.getByText("VM を作ると、ここに並びます。")).toBeDefined();
  });

  it("失敗は alert で読み上げ、読み込み直せる", async () => {
    const onRetry = vi.fn();
    renderList("error", onRetry);
    expect(screen.getByRole("alert").textContent).toContain("読み込みに失敗しました");
    await userEvent.click(screen.getByRole("button", { name: "もう一度読み込む" }));
    expect(onRetry).toHaveBeenCalledOnce();
  });

  it("ふつうのときは中身だけを出す", () => {
    renderList("ready");
    expect(screen.getByText("web-01")).toBeDefined();
    expect(screen.queryByRole("status")).toBeNull();
  });
});
