// biome-ignore-all lint/security/noSecrets: 日本語のテスト名と合成の API エラーを使う。
import { fireEvent, render, screen } from "@testing-library/react";
import type { ReactElement } from "react";
import { MemoryRouter, Route, Routes } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { ApiQueryError } from "../../api/apiErrors.ts";
import { ApiReadFeedback } from "./ApiReadFeedback.tsx";
import { isDefinitiveApiRejection } from "./apiErrors.ts";

const unauthorized = 401;
const forbidden = 403;
const notFound = 404;
const conflict = 409;
const serviceUnavailable = 503;
const errorPageLabel = "エラー画面";

const problem = (status: number): ApiQueryError =>
  new ApiQueryError({ code: "request.failed", errors: [], kind: "problem", status });

const renderFeedback = (feedback: ReactElement): void => {
  render(
    <MemoryRouter initialEntries={["/source"]}>
      <Routes>
        <Route element={feedback} path="/source" />
        <Route element={<p>{errorPageLabel}</p>} path="/error" />
      </Routes>
    </MemoryRouter>,
  );
};

describe("読み込みエラーの遷移", () => {
  it.each([unauthorized, forbidden, notFound])(
    "http status %i をエラー画面に送る",
    async (status) => {
      renderFeedback(
        <ApiReadFeedback error={problem(status)} onRetry={vi.fn()} title="読み込みエラー" />,
      );
      expect(await screen.findByText(errorPageLabel)).toBeDefined();
    },
  );

  it("複数照会で通信エラーと 404 が混在したら 404 の画面を選ぶ", async () => {
    const network = new ApiQueryError({ kind: "network" });
    renderFeedback(
      <ApiReadFeedback
        errors={[network, problem(notFound)]}
        onRetry={vi.fn()}
        title="読み込みエラー"
      />,
    );
    expect(await screen.findByText(errorPageLabel)).toBeDefined();
  });

  it("通信エラーは画面に残して再試行を表示する", () => {
    const onRetry = vi.fn();
    renderFeedback(
      <ApiReadFeedback
        error={new ApiQueryError({ kind: "network" })}
        onRetry={onRetry}
        title="読み込みエラー"
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "再試行" }));
    expect(onRetry).toHaveBeenCalledTimes(1);
    expect(screen.getByText("通信できませんでした。接続を確認してください。")).toBeDefined();
  });
});

describe("冪等キーを捨てる API 応答", () => {
  it("client error response is definitive, but server and network failures are not", () => {
    expect(isDefinitiveApiRejection(problem(conflict))).toBe(true);
    expect(isDefinitiveApiRejection(problem(serviceUnavailable))).toBe(false);
    expect(isDefinitiveApiRejection(new ApiQueryError({ kind: "network" }))).toBe(false);
  });
});
