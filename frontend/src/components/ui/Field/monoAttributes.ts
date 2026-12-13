interface MonoAttributes {
  readonly autoCapitalize: "off" | undefined;
  readonly "data-mono": boolean;
  readonly spellCheck: boolean;
}

/** 1文字ずつ見分けたい値（鍵・公開名など）では、綴りの確認と自動の大文字化を止める。 */
export const monoAttributes = (isMono: boolean): MonoAttributes => {
  if (isMono) {
    return { autoCapitalize: "off", "data-mono": true, spellCheck: false };
  }
  return { autoCapitalize: undefined, "data-mono": false, spellCheck: true };
};
