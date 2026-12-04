// 文字や印と地の組み合わせが、tokens.json の contrast.pairs のコントラスト比を満たすかを確かめる。
// 比は WCAG の相対輝度で求める。

import type { ColorToken, ContrastPair, Tokens } from "./token-source.mts";
import { aliasPattern, groupOf, valueForTheme } from "./token-source.mts";

interface ContrastResult extends ContrastPair {
  readonly ratio: number;
  readonly theme: string;
}

type TokensByName = ReadonlyMap<string, ColorToken>;

interface AliasStep {
  readonly alias: string | undefined;
  readonly value: string;
}

const hexPattern = /^#(?<hex>[0-9a-fA-F]{6})$/u;
const maxAliasDepth = 16;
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
const luminanceWeights: readonly number[] = [redWeight, greenWeight, blueWeight];
const contrastOffset = 0.05;
const ratioDigits = 2;

const aliasOf = (
  tokensByName: TokensByName,
  name: string,
  themeId: string,
  firstThemeId: string,
): AliasStep => {
  const token = tokensByName.get(name);
  if (token === undefined) {
    throw new Error(`Unknown color token: ${name}`);
  }
  const value = valueForTheme(token, themeId, firstThemeId);
  return { alias: groupOf(aliasPattern.exec(value), "name"), value };
};

const resolveColor = (
  tokensByName: TokensByName,
  name: string,
  themeId: string,
  firstThemeId: string,
): string => {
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

/** #rrggbb の index 番目の色の、線形の明るさ（0〜1）。 */
const linearChannel = (digits: string, index: number): number => {
  const start = index * hexChannelWidth;
  const value = Number.parseInt(digits.slice(start, start + hexChannelWidth), 16) / channelMax;
  if (value <= linearThreshold) {
    return value / linearDivisor;
  }
  return ((value + gammaOffset) / gammaDivisor) ** gammaExponent;
};

const relativeLuminance = (hex: string): number => {
  const digits = groupOf(hexPattern.exec(hex), "hex");
  if (digits === undefined) {
    throw new Error(`Contrast check needs #rrggbb colors: ${hex}`);
  }
  return luminanceWeights.reduce(
    (sum, weight, index): number => sum + weight * linearChannel(digits, index),
    0,
  );
};

const contrastRatio = (first: string, second: string): number => {
  const firstLuminance = relativeLuminance(first);
  const secondLuminance = relativeLuminance(second);
  const lighter = Math.max(firstLuminance, secondLuminance);
  const darker = Math.min(firstLuminance, secondLuminance);
  return (lighter + contrastOffset) / (darker + contrastOffset);
};

/** 基準を満たさない組み合わせがあれば、すべて並べて例外を投げる。 */
export const checkContrast = (tokens: Tokens): void => {
  const firstThemeId = tokens.color.themes[0].id;
  const tokensByName: TokensByName = new Map(
    tokens.color.tokens.map((token): [string, ColorToken] => [token.name, token]),
  );
  const failures = tokens.color.themes.flatMap((theme): ContrastResult[] =>
    tokens.contrast.pairs
      .map((pair): ContrastResult => {
        const ratio = contrastRatio(
          resolveColor(tokensByName, pair.fg, theme.id, firstThemeId),
          resolveColor(tokensByName, pair.bg, theme.id, firstThemeId),
        );
        return { ...pair, ratio, theme: theme.id };
      })
      .filter((result): boolean => result.ratio < result.min),
  );
  if (failures.length > 0) {
    const lines = failures.map(
      (failure): string =>
        `  ${failure.theme}: ${failure.fg} on ${failure.bg} = ${failure.ratio.toFixed(ratioDigits)} (needs ${failure.min})`,
    );
    throw new Error(`Contrast is too low:\n${lines.join("\n")}`);
  }
};
