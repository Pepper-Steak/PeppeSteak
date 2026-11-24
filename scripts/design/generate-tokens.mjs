#!/usr/bin/env node

// tokens.json（デザインの値の正本）から、CSS の変数と TypeScript のトークン名を生成する。
// --check を付けると、生成物が最新か、文字と地のコントラストが基準を満たすかだけを確かめる。

import { readFile, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import process from "node:process";

const root = resolve(import.meta.dirname, "../..");
const tokenDirectory = resolve(root, "frontend/src/presentation/ui/tokens");
const sourcePath = resolve(tokenDirectory, "tokens.json");
const cssPath = resolve(tokenDirectory, "tokens.gen.css");
const typesPath = resolve(tokenDirectory, "tokens.gen.ts");
const swatchesPath = resolve(root, "frontend/src/presentation/catalog/swatches.gen.css");
const header = "Generated from tokens.json by scripts/design/generate-tokens.mjs. Do not edit.";
const aliasPattern = /^\{(?<name>[A-Za-z0-9][A-Za-z0-9_.-]*)\}$/u;
const hexPattern = /^#(?<hex>[0-9a-fA-F]{6})$/u;
const lengthFamilies = ["spacing", "radius", "size", "weight", "shadow"];
const maxAliasDepth = 16;
const channelCount = 3;
const hexChannelWidth = 2;
const channelMax = 255;
const linearThreshold = 0.039_28;
const linearDivisor = 12.92;
const gammaOffset = 0.055;
const gammaDivisor = 1.055;
const gammaExponent = 2.4;
const redWeight = 0.2126;
const greenWeight = 0.7152;
const blueWeight = 0.0722;
const luminanceWeights = [redWeight, greenWeight, blueWeight];
const contrastOffset = 0.05;
const ratioDigits = 2;

const valueForTheme = (token, themeId, firstThemeId) => {
  if (typeof token.value === "string") {
    return token.value;
  }
  return token.value[themeId] ?? token.value[firstThemeId];
};

const aliasOf = (tokensByName, name, themeId, firstThemeId) => {
  const token = tokensByName.get(name);
  if (token === undefined) {
    throw new Error(`Unknown color token: ${name}`);
  }
  const value = valueForTheme(token, themeId, firstThemeId);
  return { alias: aliasPattern.exec(value)?.groups.name, value };
};

const resolveColor = (tokensByName, name, themeId, firstThemeId) => {
  let current = name;
  for (let depth = 0; depth < maxAliasDepth; depth += 1) {
    const { alias, value } = aliasOf(tokensByName, current, themeId, firstThemeId);
    if (alias === undefined) {
      return value;
    }
    current = alias;
  }
  throw new Error(`Alias chain is too deep: ${name}`);
};

const relativeLuminance = (hex) => {
  const digits = hexPattern.exec(hex)?.groups.hex;
  if (digits === undefined) {
    throw new Error(`Contrast check needs #rrggbb colors: ${hex}`);
  }
  const channels = Array.from({ length: channelCount }, (_, index) => {
    const start = index * hexChannelWidth;
    const value = Number.parseInt(digits.slice(start, start + hexChannelWidth), 16) / channelMax;
    if (value <= linearThreshold) {
      return value / linearDivisor;
    }
    return ((value + gammaOffset) / gammaDivisor) ** gammaExponent;
  });
  return channels.reduce((sum, channel, index) => sum + channel * luminanceWeights[index], 0);
};

const contrastRatio = (first, second) => {
  const [lighter, darker] = [relativeLuminance(first), relativeLuminance(second)].sort(
    (left, right) => right - left,
  );
  return (lighter + contrastOffset) / (darker + contrastOffset);
};

const toCssValue = (value) => {
  const alias = aliasPattern.exec(value)?.groups.name;
  if (alias === undefined) {
    return value;
  }
  return `var(--${alias})`;
};

const declarations = (entries) => entries.map(([name, value]) => `    --${name}: ${value};`);

const typeDeclarations = (type) => {
  const families = Object.entries(type.families).map(([key, stack]) => [`font-${key}`, stack]);
  const styles = type.groups.flatMap((group) =>
    group.styles.flatMap((style) => [
      [`font-size-${style.name}`, style.fontSize],
      [`line-height-${style.name}`, String(style.lineHeight)],
      [`font-weight-${style.name}`, String(style.fontWeight)],
    ]),
  );
  return [...families, ...styles];
};

const buildCss = (tokens) => {
  const [firstTheme, ...otherThemes] = tokens.color.themes;
  const colorEntries = (themeId) =>
    tokens.color.tokens.map((token) => [
      token.name,
      toCssValue(valueForTheme(token, themeId, firstTheme.id)),
    ]);
  const themeBlocks = otherThemes.map((theme) =>
    [`  [data-theme="${theme.id}"] {`, ...declarations(colorEntries(theme.id)), "  }"].join("\n"),
  );
  const otherEntries = lengthFamilies.flatMap((family) =>
    (tokens[family]?.tokens ?? []).map((token) => [token.name, token.value]),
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

const colorRoles = (tokens) => {
  const firstThemeId = tokens.color.themes[0].id;
  return tokens.color.tokens
    .filter((token) => aliasPattern.test(valueForTheme(token, firstThemeId, firstThemeId)))
    .map((token) => token.name);
};

// 部品の一覧（開発用）の色見本。画面で style 属性を使わずに、見本ごとに役割の色を当てる。
const buildSwatches = (tokens) =>
  [
    `/* ${header} */`,
    "@layer screens {",
    ...colorRoles(tokens).map(
      (name) => `  [data-swatch="${name}"] {\n    --swatch: var(--${name});\n  }`,
    ),
    "}",
    "",
  ].join("\n");

const buildTypes = (tokens) => {
  const names = [
    ...tokens.color.tokens.map((token) => token.name),
    ...lengthFamilies.flatMap((family) =>
      (tokens[family]?.tokens ?? []).map((token) => token.name),
    ),
    ...typeDeclarations(tokens.type).map(([name]) => name),
  ];
  return [
    `// ${header}`,
    "",
    ["export const tokenNames = [", ...names.map((name) => `  "${name}",`), "] as const;"].join(
      "\n",
    ),
    "",
    "export type TokenName = (typeof tokenNames)[number];",
    "",
    [
      // biome-ignore lint/security/noSecrets: 生成する TypeScript のコメントで、秘密情報ではない。
      "/** 画面と部品が使う色の役割（基本の色を除く）。 */",
      "export const colorRoleNames = [",
      ...colorRoles(tokens).map((name) => `  "${name}",`),
      "] as const satisfies readonly TokenName[];",
    ].join("\n"),
    "",
    'export const cssVar = (name: TokenName): string => "var(--".concat(name, ")");',
    "",
  ].join("\n");
};

const checkContrast = (tokens) => {
  const firstThemeId = tokens.color.themes[0].id;
  const tokensByName = new Map(tokens.color.tokens.map((token) => [token.name, token]));
  const failures = tokens.color.themes.flatMap((theme) =>
    tokens.contrast.pairs
      .map((pair) => {
        const ratio = contrastRatio(
          resolveColor(tokensByName, pair.fg, theme.id, firstThemeId),
          resolveColor(tokensByName, pair.bg, theme.id, firstThemeId),
        );
        return { ...pair, ratio, theme: theme.id };
      })
      .filter((result) => result.ratio < result.min),
  );
  if (failures.length > 0) {
    const lines = failures.map(
      (failure) =>
        `  ${failure.theme}: ${failure.fg} on ${failure.bg} = ${failure.ratio.toFixed(ratioDigits)} (needs ${failure.min})`,
    );
    throw new Error(`Contrast is too low:\n${lines.join("\n")}`);
  }
};

const readIfExists = async (path) => {
  try {
    return await readFile(path, "utf8");
  } catch (error) {
    if (error.code === "ENOENT") {
      return null;
    }
    throw error;
  }
};

const checkGenerated = async (css, types, swatches) => {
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

const main = async () => {
  const tokens = JSON.parse(await readFile(sourcePath, "utf8"));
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

main().catch((error) => {
  process.stderr.write(`${String(error.message ?? error)}\n`);
  process.exitCode = 1;
});
