#!/usr/bin/env node

// 画面と部品の CSS・TSX に、トークンを使わない値が書かれていないかを確かめる。
// - CSS: 色コード（#rgb、rgb()、hsl() など）と px の直書き。px は @media の条件だけ許す。
// - CSS・TSX: 基本の色（tokens.json で値が直接の色のもの）の直接参照。役割の名前を使う。
// - TSX: 共通部品（presentation/ui）以外での style 属性。

import { readdir, readFile } from "node:fs/promises";
import { relative, resolve, sep } from "node:path";
import process from "node:process";
import { groupOf, readTokens } from "./token-source.mts";

interface Finding {
  readonly line: string;
  readonly number: number;
  readonly reason: string;
}

interface Problem extends Finding {
  readonly path: string;
}

type Palette = ReadonlySet<string>;

const root = resolve(import.meta.dirname, "../..");
const presentation = resolve(root, "frontend/src/presentation");
const uiDirectory = resolve(presentation, "ui");
const tokenSource = resolve(uiDirectory, "tokens/tokens.json");
const colorLiteral = /#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab|lab|lch|hwb)\(/u;
const pixelLiteral = /(?<![\w-])\d*\.?\d+px\b/u;
const variableReference = /\bvar\(\s*--(?<name>[\w-]+)/gu;
const styleAttribute = /\sstyle=\{/u;
const commentPattern = /\/\*[\s\S]*?\*\//gu;
const reasons = {
  // biome-ignore lint/security/noSecrets: 利用者向けの案内文で、秘密情報ではない。
  color: "色はトークン（var(--…)）で書く",
  // biome-ignore lint/security/noSecrets: 利用者向けの案内文で、秘密情報ではない。
  palette: "基本の色ではなく役割の名前（--accent など）を使う",
  // biome-ignore lint/security/noSecrets: 利用者向けの案内文で、秘密情報ではない。
  pixel: "大きさはトークン（var(--…)）で書く",
  // biome-ignore lint/security/noSecrets: 利用者向けの案内文で、秘密情報ではない。
  style: "画面では style を使わず、共通部品とクラスで組む",
} as const;

const listFiles = async (directory: string): Promise<string[]> => {
  const entries = await readdir(directory, { withFileTypes: true });
  const nested = await Promise.all(
    entries.map((entry): Promise<string[]> | string[] => {
      const path = resolve(directory, entry.name);
      if (entry.isDirectory()) {
        return listFiles(path);
      }
      return [path];
    }),
  );
  return nested.flat();
};

const paletteNames = async (): Promise<Palette> => {
  const tokens = await readTokens(tokenSource);
  return new Set(
    tokens.color.tokens
      .filter((token): boolean => typeof token.value === "string" && token.value.startsWith("#"))
      .map((token): string => token.name),
  );
};

const findInLines = (
  text: string,
  reason: string,
  isProblem: (line: string) => boolean,
): Finding[] =>
  text
    .split("\n")
    .map((line, index): Finding => ({ line, number: index + 1, reason }))
    .filter(({ line }): boolean => isProblem(line));

const paletteProblems = (text: string, palette: Palette): Finding[] =>
  findInLines(text, reasons.palette, (line): boolean =>
    line.matchAll(variableReference).some((match): boolean => {
      const name = groupOf(match, "name");
      return name !== undefined && palette.has(name);
    }),
  );

const cssProblems = (text: string, palette: Palette): Finding[] => {
  const withoutComments = text.replace(commentPattern, (comment): string =>
    comment.replace(/[^\n]/gu, ""),
  );
  const colors = findInLines(withoutComments, reasons.color, (line): boolean =>
    colorLiteral.test(line),
  );
  const pixels = findInLines(
    withoutComments,
    reasons.pixel,
    (line): boolean => pixelLiteral.test(line) && !line.trimStart().startsWith("@media"),
  );
  return [...colors, ...pixels, ...paletteProblems(withoutComments, palette)];
};

const styleProblems = (path: string, text: string): Finding[] => {
  if (path.startsWith(uiDirectory + sep)) {
    return [];
  }
  return findInLines(text, reasons.style, (line): boolean => styleAttribute.test(line));
};

const tsxProblems = (path: string, text: string, palette: Palette): Finding[] => [
  ...styleProblems(path, text),
  ...paletteProblems(text, palette),
];

const findingsFor = (path: string, text: string, palette: Palette): Finding[] => {
  if (path.endsWith(".gen.css") || path.endsWith(".gen.ts")) {
    return [];
  }
  if (path.endsWith(".css")) {
    return cssProblems(text, palette);
  }
  if (path.endsWith(".tsx")) {
    return tsxProblems(path, text, palette);
  }
  return [];
};

const problemsFor = async (path: string, palette: Palette): Promise<Problem[]> => {
  const text = await readFile(path, "utf8");
  return findingsFor(path, text, palette).map(
    ({ line, number, reason }): Problem => ({ line, number, reason, path }),
  );
};

const main = async (): Promise<void> => {
  const palette = await paletteNames();
  const files = await listFiles(presentation);
  const problems = (
    await Promise.all(files.map((path): Promise<Problem[]> => problemsFor(path, palette)))
  ).flat();
  if (problems.length > 0) {
    const lines = problems.map(
      (problem): string =>
        `${relative(root, problem.path)}:${problem.number}: ${problem.reason}\n  ${problem.line.trim()}`,
    );
    throw new Error(`Raw design values found:\n${lines.join("\n")}`);
  }
  process.stdout.write("No raw design values in presentation.\n");
};

const messageOf = (error: unknown): string => {
  if (error instanceof Error) {
    return error.message;
  }
  return String(error);
};

main().catch((error: unknown): void => {
  process.stderr.write(`${messageOf(error)}\n`);
  process.exitCode = 1;
});
