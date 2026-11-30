#!/usr/bin/env node

// tokens.json（デザインの値の正本）から、CSS の変数と TypeScript のトークン名を生成する。
// --check を付けると、生成物が最新か、文字と地のコントラストが基準を満たすかだけを確かめる。

import { readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import process from "node:process";
import { checkContrast } from "./contrast.mts";
import type { Tokens, TypeScale } from "./token-source.mts";
import {
  aliasPattern,
  familyTokens,
  groupOf,
  readTokens,
  tokenFamilies,
  valueForTheme,
} from "./token-source.mts";

/** CSS の変数名と値。 */
type Entry = readonly [name: string, value: string];

const root = resolve(import.meta.dirname, "../..");
const tokenDirectory = resolve(root, "frontend/src/presentation/ui/tokens");
const sourcePath = resolve(tokenDirectory, "tokens.json");
const cssPath = resolve(tokenDirectory, "tokens.gen.css");
const typesPath = resolve(tokenDirectory, "tokens.gen.ts");
const swatchesPath = resolve(root, "frontend/src/presentation/catalog/swatches.gen.css");
const header = "Generated from tokens.json by scripts/design/generate-tokens.mts. Do not edit.";

const toCssValue = (value: string): string => {
  const alias = groupOf(aliasPattern.exec(value), "name");
  if (alias === undefined) {
    return value;
  }
  return `var(--${alias})`;
};

const declarations = (entries: readonly Entry[]): string[] =>
  entries.map(([name, value]): string => `    --${name}: ${value};`);

const typeDeclarations = (type: TypeScale): Entry[] => {
  const families = Object.entries(type.families).map(
    ([key, stack]): Entry => [`font-${key}`, stack],
  );
  const styles = type.groups.flatMap((group): Entry[] =>
    group.styles.flatMap((style): Entry[] => [
      [`font-size-${style.name}`, style.fontSize],
      [`line-height-${style.name}`, String(style.lineHeight)],
      [`font-weight-${style.name}`, String(style.fontWeight)],
    ]),
  );
  return [...families, ...styles];
};

const buildCss = (tokens: Tokens): string => {
  const [firstTheme, ...otherThemes] = tokens.color.themes;
  const colorEntries = (themeId: string): Entry[] =>
    tokens.color.tokens.map(
      (token): Entry => [token.name, toCssValue(valueForTheme(token, themeId, firstTheme.id))],
    );
  const themeBlocks = otherThemes.map((theme): string =>
    [`  [data-theme="${theme.id}"] {`, ...declarations(colorEntries(theme.id)), "  }"].join("\n"),
  );
  const otherEntries = tokenFamilies.flatMap((family): Entry[] =>
    familyTokens(tokens, family).map((token): Entry => [token.name, token.value]),
  );
  return [
    `/* ${header} */`,
    "@layer tokens, base, ui, screens;",
    "",
    "@layer tokens {",
    `  :root,\n  [data-theme="${firstTheme.id}"] {`,
    ...declarations(colorEntries(firstTheme.id)),
    "  }",
    ...themeBlocks,
    "  :root {",
    ...declarations([...otherEntries, ...typeDeclarations(tokens.type)]),
    "  }",
    "}",
    "",
  ].join("\n");
};

const colorRoles = (tokens: Tokens): string[] => {
  const firstThemeId = tokens.color.themes[0].id;
  return tokens.color.tokens
    .filter((token): boolean => aliasPattern.test(valueForTheme(token, firstThemeId, firstThemeId)))
    .map((token): string => token.name);
};

// 部品の一覧（開発用）の色見本。画面で style 属性を使わずに、見本ごとに役割の色を当てる。
const buildSwatches = (tokens: Tokens): string =>
  [
    `/* ${header} */`,
    "@layer screens {",
    ...colorRoles(tokens).map(
      (name): string => `  [data-swatch="${name}"] {\n    --swatch: var(--${name});\n  }`,
    ),
    "}",
    "",
  ].join("\n");

const buildTypes = (tokens: Tokens): string => {
  const names = [
    ...colorRoles(tokens),
    ...tokenFamilies.flatMap((family): string[] =>
      familyTokens(tokens, family).map((token): string => token.name),
    ),
    ...typeDeclarations(tokens.type).map(([name]): string => name),
  ];
  return [
    `// ${header}`,
    "",
    [
      "export const tokenNames = [",
      ...names.map((name): string => `  "${name}",`),
      "] as const;",
    ].join("\n"),
    "",
    "export type TokenName = (typeof tokenNames)[number];",
    "",
    [
      // biome-ignore lint/security/noSecrets: 生成する TypeScript のコメントで、秘密情報ではない。
      "/** 画面と部品が使う色の役割（基本の色を除く）。 */",
      "export const colorRoleNames = [",
      ...colorRoles(tokens).map((name): string => `  "${name}",`),
      "] as const satisfies readonly TokenName[];",
    ].join("\n"),
    "",
    'export const cssVar = (name: TokenName): string => "var(--".concat(name, ")");',
    "",
  ].join("\n");
};

const isMissingFile = (error: unknown): boolean =>
  error instanceof Error && "code" in error && error.code === "ENOENT";

const readIfExists = async (path: string): Promise<string | undefined> => {
  try {
    return await readFile(path, "utf8");
  } catch (error: unknown) {
    if (isMissingFile(error)) {
      return;
    }
    throw error;
  }
};

const checkGenerated = async (css: string, types: string, swatches: string): Promise<void> => {
  const [currentCss, currentTypes, currentSwatches] = await Promise.all([
    readIfExists(cssPath),
    readIfExists(typesPath),
    readIfExists(swatchesPath),
  ]);
  if (currentCss !== css || currentTypes !== types || currentSwatches !== swatches) {
    throw new Error("Generated tokens are stale. Run pnpm run generate:tokens.");
  }
  process.stdout.write("Generated tokens are current and contrast passes.\n");
};

const main = async (): Promise<void> => {
  const tokens = await readTokens(sourcePath);
  checkContrast(tokens);
  const css = buildCss(tokens);
  const types = buildTypes(tokens);
  const swatches = buildSwatches(tokens);
  if (process.argv.includes("--check")) {
    await checkGenerated(css, types, swatches);
    return;
  }
  await Promise.all([
    writeFile(cssPath, css, "utf8"),
    writeFile(typesPath, types, "utf8"),
    writeFile(swatchesPath, swatches, "utf8"),
  ]);
  process.stdout.write("Generated tokens.\n");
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
