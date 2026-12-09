// biome-ignore-all lint/security/noSecrets: 合成の画面データを使う。
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import {
  apiErrorScreens,
  renderRedirectScreen,
} from "./borrower-workflow-presentational-fixtures.tsx";

describe("読み込みエラーの画面遷移", () => {
  it.each(apiErrorScreens)("$name は 404 をエラー画面へ送る", async ({ element }) => {
    renderRedirectScreen(element);
    expect(await screen.findByText("エラー画面")).toBeDefined();
  });
});
