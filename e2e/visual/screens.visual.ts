// biome-ignore-all lint/security/noSecrets: 画面名の日本語の文字列で、秘密情報ではない。

import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { setTimeout as sleep } from "node:timers/promises";
import { expect, test as it, type Page } from "@playwright/test";
import { hasScenarioCoverage } from "./coverage.ts";
import { mockApi } from "./openapi-mock.ts";
import type { Tally } from "./openapi-mock-response-types.ts";
import { type Scenario, scenarios } from "./scenarios.ts";

const outputDir = join(import.meta.dirname, "..", "visual-results");
const viewport = { height: 900, width: 1280 };
const quietMs = 300;
const idleTimeoutMs = 10_000;
const indexWidth = 2;
const jsonIndent = 2;

const slug = (value: string): string => value.replaceAll("/", "_").replaceAll(" ", "");
const stateLabel = (scenario: Scenario): string =>
  Object.entries(scenario.states)
    .map(([key, value]) => `${key}=${value}`)
    .join(",");

const hasHang = (scenario: Scenario): boolean =>
  Object.values(scenario.overrides).some((override) => override.hang === true);

/**
 * 画面が API を呼び終えたか。
 * 応答が揃った後に次の取得が始まることがあるため、少しのあいだ増えないことも確かめる。
 */
const isSettled = async (scenario: Scenario, tally: Tally): Promise<boolean> => {
  const before = tally.answered;
  await sleep(quietMs);
  if (hasHang(scenario)) {
    return tally.pending > 0;
  }
  return (
    (scenario.noApi === true || before > 0) && tally.pending === 0 && tally.answered === before
  );
};

/** 時間内に落ち着かなければ false を返す。未実装の画面でも撮影は続け、レポートで知らせる。 */
const hasSettled = async (scenario: Scenario, tally: Tally, deadline: number): Promise<boolean> => {
  if (await isSettled(scenario, tally)) {
    return true;
  }
  if (Date.now() >= deadline) {
    return false;
  }
  return hasSettled(scenario, tally, deadline);
};

const open = async (
  page: Page,
  scenario: Scenario,
): Promise<{ readonly errors: string[]; readonly settled: boolean; readonly tally: Tally }> => {
  await page.setViewportSize(viewport);
  const errors: string[] = [];
  page.on("pageerror", (error) => {
    errors.push(error.message);
  });
  const tally = await mockApi(page, scenario.overrides);
  await page.goto(`/console/${scenario.path}`);
  const quiet = await hasSettled(scenario, tally, Date.now() + idleTimeoutMs);
  const settled = quiet && hasScenarioCoverage(scenario, tally.used);
  return { errors, settled, tally };
};

const writeRecord = async (
  index: number,
  scenario: Scenario,
  tally: Tally,
  details: { readonly errors: string[]; readonly file: string; readonly settled: boolean },
): Promise<void> => {
  const record = {
    consoleErrors: details.errors,
    file: details.file,
    settled: details.settled,
    screen: scenario.screen,
    states: scenario.states,
    unmatched: tally.unmatched,
    usedOperations: [...tally.used],
  };
  const name = `${String(index).padStart(indexWidth, "0")}.json`;
  await writeFile(join(outputDir, name), JSON.stringify(record, undefined, jsonIndent));
};

it.describe("画面の状態", () => {
  for (const [index, scenario] of scenarios.entries()) {
    const label = stateLabel(scenario);
    it(`${scenario.screen} ${label}`, async ({ page }) => {
      await mkdir(outputDir, { recursive: true });
      const { errors, settled, tally } = await open(page, scenario);
      const file = `${String(index).padStart(indexWidth, "0")}-${slug(scenario.screen)}-${slug(label)}.png`;
      await page.screenshot({ fullPage: true, path: join(outputDir, file) });
      await writeRecord(index, scenario, tally, { errors, file, settled });
      expect(errors).toStrictEqual([]);
    });
  }
});
