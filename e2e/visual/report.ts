// biome-ignore-all lint/security/noSecrets: 見出し・状態名の日本語の文字列で、秘密情報ではない。

import { readdir, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import process from "node:process";

interface Shot {
  readonly screen: string;
  readonly states: Readonly<Record<string, string>>;
  readonly settled: boolean;
  readonly unmatched: readonly string[];
  readonly consoleErrors: readonly string[];
}

interface ScreenSpec {
  readonly screen: string;
  readonly states: Map<string, Set<string>>;
}

interface Cursor {
  role: string;
  current: ScreenSpec | undefined;
}

interface Tally {
  readonly lines: string[];
  missing: number;
  total: number;
}

const root = join(import.meta.dirname, "..", "..");
const results = join(import.meta.dirname, "..", "visual-results");
const roles = new Set(["借り手", "公開側", "貸し手"]);
const listValues = ["normal", "empty", "loading", "failed"];
const heading = /^(?<hashes>#{2,3}) (?<title>.+)$/u;
const backticked = /`(?<body>[^`]+)`/gu;
const keyedToken = /^(?<key>[a-zA-Z]+): (?<value>[a-zA-Z_]+)$/u;
const plainToken = /^[a-zA-Z_]+$/u;
const sectionLevel = 2;
const summaryLines = 3;

const isRecord = (value: unknown): value is Record<string, unknown> =>
  value instanceof Object && !Array.isArray(value);

const strings = (value: unknown): string[] => {
  if (!Array.isArray(value)) {
    return [];
  }
  return value.filter((item): item is string => typeof item === "string");
};

const toShot = (value: unknown): Shot | undefined => {
  if (!isRecord(value)) {
    return undefined;
  }
  const { consoleErrors, screen, settled, states, unmatched } = value;
  if (typeof screen !== "string" || !isRecord(states)) {
    return undefined;
  }
  const entries = Object.entries(states).filter(
    (entry): entry is [string, string] => typeof entry[1] === "string",
  );
  return {
    consoleErrors: strings(consoleErrors),
    screen,
    settled: settled === true,
    states: Object.fromEntries(entries),
    unmatched: strings(unmatched),
  };
};

const loadShots = async (): Promise<Shot[]> => {
  const names = (await readdir(results)).filter((name) => name.endsWith(".json")).sort();
  const parsed = await Promise.all(
    names.map(
      async (name): Promise<unknown> => JSON.parse(await readFile(join(results, name), "utf8")),
    ),
  );
  return parsed.flatMap((value) => toShot(value) ?? []);
};

const roleOf = (title: string): string => {
  if (roles.has(title)) {
    return title;
  }
  return "";
};

const applyHeading = (
  cursor: Cursor,
  screens: ScreenSpec[],
  hashes: string,
  title: string,
): void => {
  cursor.current = undefined;
  if (hashes.length === sectionLevel) {
    cursor.role = roleOf(title);
    return;
  }
  if (cursor.role !== "") {
    cursor.current = { screen: `${cursor.role}/${title}`, states: new Map() };
    screens.push(cursor.current);
  }
};

/** 1行から `設定名: 値` と、続く `値` を読み取る。 */
const collectStates = (line: string): Map<string, Set<string>> => {
  const found = new Map<string, Set<string>>();
  let key = "";
  for (const match of line.matchAll(backticked)) {
    const { body = "" } = match.groups ?? {};
    const { key: nextKey, value } = keyedToken.exec(body)?.groups ?? {};
    if (nextKey !== undefined && value !== undefined) {
      key = nextKey;
      found.set(key, new Set([value]));
    } else if (plainToken.test(body)) {
      found.get(key)?.add(body);
    }
  }
  return found;
};

const applyState = (spec: ScreenSpec, line: string): void => {
  if (line.includes("一覧の4状態")) {
    spec.states.set("list", new Set(listValues));
  }
  for (const [key, values] of collectStates(line)) {
    spec.states.set(key, values);
  }
};

/** screens.md の「画面/状態」を、`設定名: 値` と「一覧の4状態」から読み取る。 */
const parseSpec = (text: string): ScreenSpec[] => {
  const screens: ScreenSpec[] = [];
  const cursor: Cursor = { current: undefined, role: "" };
  for (const line of text.split("\n")) {
    const { hashes, title } = heading.exec(line)?.groups ?? {};
    if (hashes !== undefined && title !== undefined) {
      applyHeading(cursor, screens, hashes, title);
    } else if (cursor.current !== undefined) {
      applyState(cursor.current, line);
    }
  }
  return screens;
};

const isCaptured = (shots: readonly Shot[], screen: string, key: string, value: string): boolean =>
  shots.some((shot) => shot.screen === screen && shot.settled && shot.states[key] === value);

const statusMarks = new Map<boolean, string>([
  [true, "✅"],
  [false, "❌"],
]);

const renderStates = (spec: ScreenSpec, shots: readonly Shot[], tally: Tally): void => {
  for (const [key, values] of spec.states) {
    const marks = [...values].map((value) => {
      const hasShot = isCaptured(shots, spec.screen, key, value);
      tally.total += 1;
      tally.missing += Number(!hasShot);
      return `${statusMarks.get(hasShot)} ${value}`;
    });
    tally.lines.push(`- \`${key}\`: ${marks.join(" / ")}`);
  }
};

const renderUnsettled = (spec: ScreenSpec, shots: readonly Shot[], tally: Tally): void => {
  const unsettled = shots.filter((shot) => shot.screen === spec.screen && !shot.settled);
  for (const shot of unsettled) {
    tally.lines.push(
      `- ⚠ ${JSON.stringify(shot.states)}: API の呼び出しが落ち着かず、撮れていない（未実装の画面か、ルートが無い可能性）`,
    );
  }
};

const renderScreen = (spec: ScreenSpec, shots: readonly Shot[], tally: Tally): void => {
  const count = shots.filter((shot) => shot.screen === spec.screen).length;
  tally.lines.push(`## ${spec.screen}`, "", `撮影した枚数: ${count}`, "");
  if (count === 0) {
    tally.lines.push("- ❌ この画面はまだ撮れていない（ルートか撮影の定義がない）", "");
    tally.missing += 1;
    return;
  }
  renderStates(spec, shots, tally);
  renderUnsettled(spec, shots, tally);
  tally.lines.push("");
};

const renderNoise = (shots: readonly Shot[]): string[] => {
  const noisy = shots.filter((shot) => shot.unmatched.length > 0 || shot.consoleErrors.length > 0);
  const lines = ["## 契約に無い API 呼び出し・ページのエラー", ""];
  if (noisy.length === 0) {
    return [...lines, "なし"];
  }
  return [
    ...lines,
    ...noisy.map(
      (shot) =>
        `- ${shot.screen} ${JSON.stringify(shot.states)}: ${[...shot.unmatched, ...shot.consoleErrors].join(" / ")}`,
    ),
  ];
};

const run = async (): Promise<void> => {
  const shots = await loadShots();
  const specs = parseSpec(await readFile(join(root, "docs", "architecture", "screens.md"), "utf8"));
  const tally: Tally = { lines: [], missing: 0, total: 0 };
  for (const spec of specs) {
    renderScreen(spec, shots, tally);
  }
  const header = [
    "# 画面の状態の撮影結果",
    "",
    `状態の抜け: ${tally.missing} 件（資料にある状態 ${tally.total} 件のうち）`,
    "",
  ];
  const report = [...header, ...tally.lines, ...renderNoise(shots), ""].join("\n");
  await writeFile(join(results, "report.md"), report);
  process.stdout.write(`${header.slice(0, summaryLines).join("\n")}\n`);
};

await run();
