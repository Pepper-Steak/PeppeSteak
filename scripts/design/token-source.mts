// tokens.json（デザインの値の正本）の形と、値の読み方。

import { readFile } from "node:fs/promises";

export const tokenFamilies = ["spacing", "radius", "size", "weight", "shadow", "motion"] as const;

export type TokenFamily = (typeof tokenFamilies)[number];

/** 1つの値、またはテーマごとの値。 */
export type ThemedValue = string | Readonly<Record<string, string>>;

export interface ColorToken {
  readonly name: string;
  readonly value: ThemedValue;
}

export interface Theme {
  readonly id: string;
}

export interface ContrastPair {
  readonly fg: string;
  readonly bg: string;
  readonly min: number;
}

export interface ValueToken {
  readonly name: string;
  readonly value: string;
}

export interface TypeStyle {
  readonly name: string;
  readonly fontSize: string;
  readonly lineHeight: number;
  readonly fontWeight: number;
}

export interface TypeScale {
  readonly families: Readonly<Record<string, string>>;
  readonly groups: readonly { readonly styles: readonly TypeStyle[] }[];
}

export interface Tokens
  extends Partial<Record<TokenFamily, { readonly tokens: readonly ValueToken[] }>> {
  readonly color: {
    readonly themes: readonly [Theme, ...Theme[]];
    readonly tokens: readonly ColorToken[];
  };
  readonly contrast: { readonly pairs: readonly ContrastPair[] };
  readonly type: TypeScale;
}

/** 別のトークンを指す値（{name}）。 */
export const aliasPattern = /^\{(?<name>[A-Za-z0-9][A-Za-z0-9_.-]*)\}$/u;

export const readTokens = async (path: string): Promise<Tokens> => {
  const tokens: Tokens = JSON.parse(await readFile(path, "utf8"));
  return tokens;
};

/** 名前付きの捕獲グループの値。 */
export const groupOf = (
  match: RegExpExecArray | RegExpMatchArray | null,
  group: string,
): string | undefined => match?.groups?.[group];

export const valueForTheme = (token: ColorToken, themeId: string, firstThemeId: string): string => {
  if (typeof token.value === "string") {
    return token.value;
  }
  const value = token.value[themeId] ?? token.value[firstThemeId];
  if (value === undefined) {
    throw new Error(`No value for theme ${themeId}: ${token.name}`);
  }
  return value;
};

export const familyTokens = (tokens: Tokens, family: TokenFamily): readonly ValueToken[] =>
  tokens[family]?.tokens ?? [];
