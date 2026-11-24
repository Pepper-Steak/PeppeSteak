import type { LucideIcon } from "lucide-react";
import type { ReactElement } from "react";

const pixelBySize: Record<IconSize, number> = { default: 18, small: 16 };
const strokeWidth = 1.8;

export type IconSize = "default" | "small";

export interface IconProps {
  readonly icon: LucideIcon;
  readonly size?: IconSize | undefined;
  /** 意味のあるアイコンだけに付ける。付けないと読み上げから外す。 */
  readonly label?: string | undefined;
}

/** 線の太さ 1.8 の Lucide のアイコン。意味の対応は ui-guidelines.md の「アイコン」。 */
export const Icon = ({ icon: Glyph, size = "default", label }: IconProps): ReactElement => {
  if (label === undefined) {
    return <Glyph aria-hidden="true" size={pixelBySize[size]} strokeWidth={strokeWidth} />;
  }
  return <Glyph aria-label={label} role="img" size={pixelBySize[size]} strokeWidth={strokeWidth} />;
};
