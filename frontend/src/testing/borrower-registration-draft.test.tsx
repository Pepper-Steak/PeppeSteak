// biome-ignore-all lint/security/noSecrets: 画面のラベルと合成テスト入力だけを記述する。
import { fireEvent, render, screen } from "@testing-library/react";
import type { ComponentProps, ReactElement } from "react";
import { createMemoryRouter, Link, RouterProvider } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { browserBorrowerRegistrationDraft as store } from "../infrastructure/lending/borrowerRegistrationDraftStorage.ts";
import { BorrowerRegistrationPresentational } from "../presentation/lending/registration/BorrowerRegistrationPresentational.tsx";
import { useBorrowerRegistrationDraft } from "../presentation/lending/registration/useBorrowerRegistrationDraft.ts";

type View = ComponentProps<typeof BorrowerRegistrationPresentational>;
const viewer = "owner-a";
const formHref = "/register";
const awayHref = "/borrowers";
const presets = [{ body: "上限を自分で入力します。", title: "自分で決める", value: "custom" }];
const memoLabel = "誰に渡すかのメモ";
const cpuLabel = "CPU コア数";
const sampleMemo = "テストの相手";
const awayLabel = "借り手へ";
const backLabel = "登録へ戻る";

// biome-ignore lint/style/useComponentExportOnlyModules: テスト内でレンダリングするだけで、HMR の公開対象ではない。
const Fixture = (): ReactElement => {
  const draft = useBorrowerRegistrationDraft(store, viewer, true);
  const field = (name: keyof typeof draft.values): View["form"]["fields"]["displayName"] => ({
    setValue: (value: string): void => draft.change({ ...draft.values, [name]: value }),
    value: draft.values[name],
  });
  return (
    <>
      <Link to={awayHref}>{awayLabel}</Link>
      <BorrowerRegistrationPresentational
        busy={false}
        draft={draft.notice}
        form={{
          fields: {
            cpuCores: field("cpuCores"),
            displayName: field("displayName"),
            expiresAt: field("expiresAt"),
            instanceCount: field("instanceCount"),
            memoryMiB: field("memoryMiB"),
            publicNameCount: field("publicNameCount"),
            storageGiB: field("storageGiB"),
          },
          onPresetChange: vi.fn(),
          preset: "custom",
          presets,
        }}
        state={{ kind: "editing", onRegister: vi.fn() }}
      />
    </>
  );
};

const renderFixture = (): ReturnType<typeof render> =>
  render(
    <RouterProvider
      router={createMemoryRouter(
        [
          { element: <Fixture />, path: formHref },
          { element: <Link to={formHref}>{backLabel}</Link>, path: awayHref },
        ],
        { initialEntries: [formHref] },
      )}
    />,
  );

const fill = (): void => {
  fireEvent.change(screen.getByLabelText(memoLabel), { target: { value: sampleMemo } });
  fireEvent.change(screen.getByLabelText(cpuLabel), { target: { value: "2" } });
};

const leave = (): void => {
  fireEvent.click(screen.getByRole("link", { name: awayLabel }));
};

const startFixture = (): ReturnType<typeof render> => {
  globalThis.sessionStorage.clear();
  return renderFixture();
};

describe("借り手の登録の下書き", () => {
  it("再表示で条件だけを復元し、別の利用者には見せない", () => {
    const first = startFixture();
    fill();
    expect(store.read("owner-b")).toBeUndefined();
    expect(globalThis.sessionStorage.getItem(globalThis.sessionStorage.key(0) ?? "")).not.toContain(
      sampleMemo,
    );
    first.unmount();
    renderFixture();
    expect(screen.getByText("入力の下書きを復元しました。")).toBeDefined();
    expect(screen.getByDisplayValue("2")).toBe(screen.getByLabelText(cpuLabel));
    expect(screen.queryByDisplayValue(sampleMemo)).toBeNull();
  });

  it("移動の中止で入力が残り、捨てて移動すると消える", async () => {
    startFixture();
    fill();
    leave();
    fireEvent.click(screen.getByRole("button", { name: "入力を続ける" }));
    expect(screen.getByDisplayValue(sampleMemo)).toBe(screen.getByLabelText(memoLabel));
    leave();
    fireEvent.click(screen.getByRole("button", { name: "下書きを捨てて移動" }));
    await screen.findByRole("link", { name: backLabel });
    expect(store.read(viewer)).toBeUndefined();
  });

  it("残して移動したあと、登録に戻ると条件だけを復元して消去できる", async () => {
    startFixture();
    fill();
    leave();
    fireEvent.click(screen.getByRole("button", { name: "下書きを残して移動" }));
    fireEvent.click(await screen.findByRole("link", { name: backLabel }));
    await screen.findByText("入力の下書きを復元しました。");
    expect(screen.getByDisplayValue("2")).toBe(screen.getByLabelText(cpuLabel));
    expect(screen.queryByDisplayValue(sampleMemo)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "下書きを消す" }));
    expect(store.read(viewer)).toBeUndefined();
  });
});
