#!/usr/bin/env node

// 画面と部品の CSS・TSX に、トークンを使わない値が書かれていないかを確かめる。
// - CSS: 色コード（#rgb、rgb()、hsl() など）と px の直書き。px は @media の条件だけ許す。
// - CSS・TSX: 基本の色（tokens.json で値が直接の色のもの）の直接参照。役割の名前を使う。
// - CSS・TSX: どの CSS でも宣言されていないカスタムプロパティの参照（var(--…)）。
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

/** 検査に使う名前の一覧。palette は基本の色、declared は CSS で宣言されたカスタムプロパティ。 */
interface Names {
  readonly declared: ReadonlySet<string>;
  readonly palette: Palette;
}

const root = resolve(import.meta.dirname, "../..");
const presentation = resolve(root, "frontend/src/presentation");
const uiDirectory = resolve(presentation, "ui");
const tokenSource = resolve(uiDirectory, "tokens/tokens.json");
const colorLiteral = /#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|oklch|oklab|lab|lch|hwb)\(/u;
const pixelLiteral = /(?<![\w-])\d*\.?\d+px\b/u;
const variableReference = /\bvar\(\s*--(?<name>[\w-]+)/gu;
const variableDeclaration = /(?<![\w-])--(?<name>[\w-]+)\s*:/gu;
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
  // biome-ignore lint/security/noSecrets: 利用者向けの案内文で、秘密情報ではない。
  undeclared: "宣言されていないカスタムプロパティを参照している",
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

const withoutCssComments = (text: string): string =>
  text.replace(commentPattern, (comment): string => comment.replace(/[^\n]/gu, ""));

const hasReferenceMatching = (line: string, isProblem: (name: string) => boolean): boolean =>
  line.matchAll(variableReference).some((match): boolean => {
    const name = groupOf(match, "name");
    return name !== undefined && isProblem(name);
  });

const referenceProblems = (text: string, names: Names): Finding[] => [
  ...findInLines(text, reasons.palette, (line): boolean =>
    hasReferenceMatching(line, (name): boolean => names.palette.has(name)),
  ),
  ...findInLines(text, reasons.undeclared, (line): boolean =>
    hasReferenceMatching(line, (name): boolean => !names.declared.has(name)),
  ),
];

const cssProblems = (text: string, names: Names): Finding[] => {
  const withoutComments = withoutCssComments(text);
  const colors = findInLines(withoutComments, reasons.color, (line): boolean =>
    colorLiteral.test(line),
  );
  const pixels = findInLines(
    withoutComments,
    reasons.pixel,
    (line): boolean => pixelLiteral.test(line) && !line.trimStart().startsWith("@media"),
  );
  return [...colors, ...pixels, ...referenceProblems(withoutComments, names)];
};

const styleProblems = (path: string, text: string): Finding[] => {
  if (path.startsWith(uiDirectory + sep)) {
    return [];
  }
  return findInLines(text, reasons.style, (line): boolean => styleAttribute.test(line));
};

const tsxProblems = (path: string, text: string, names: Names): Finding[] => [
  ...styleProblems(path, text),
  ...referenceProblems(text, names),
];

const findingsFor = (path: string, text: string, names: Names): Finding[] => {
  if (path.endsWith(".gen.css") || path.endsWith(".gen.ts")) {
    return [];
  }
  if (path.endsWith(".css")) {
    return cssProblems(text, names);
  }
  if (path.endsWith(".tsx")) {
    return tsxProblems(path, text, names);
  }
  return [];
};

// 生成した tokens.gen.css なども含め、presentation の CSS で宣言された名前を集める。
const declaredNames = async (files: readonly string[]): Promise<ReadonlySet<string>> => {
  const texts = await Promise.all(
    files
      .filter((path): boolean => path.endsWith(".css"))
      .map((path): Promise<string> => readFile(path, "utf8")),
  );
  return new Set(
    texts.flatMap((text): string[] =>
      withoutCssComments(text)
        .matchAll(variableDeclaration)
        .map((match): string | undefined => groupOf(match, "name"))
        .filter((name): name is string => name !== undefined)
        .toArray(),
    ),
  );
};

const problemsFor = async (path: string, names: Names): Promise<Problem[]> => {
  const text = await readFile(path, "utf8");
  return findingsFor(path, text, names).map(
    ({ line, number, reason }): Problem => ({ line, number, reason, path }),
  );
};

const main = async (): Promise<void> => {
  const files = await listFiles(presentation);
  const names: Names = { declared: await declaredNames(files), palette: await paletteNames() };
  const problems = (
    await Promise.all(files.map((path): Promise<Problem[]> => problemsFor(path, names)))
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
