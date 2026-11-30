import type { LucideIcon } from "lucide-react";
import type { ReactElement } from "react";
import "./Icon.css";

export type IconSize = "default" | "small";

export interface IconProps {
  readonly icon: LucideIcon;
  readonly size?: IconSize | undefined;
  /** 意味のあるアイコンだけに付ける。付けないと読み上げから外す。 */
  readonly label?: string | undefined;
}

/** Lucide のアイコン。意味の対応は ui-guidelines.md の「アイコン」。 */
export const Icon = ({ icon: Glyph, size = "default", label }: IconProps): ReactElement => {
  if (label === undefined) {
    return <Glyph aria-hidden="true" className="ps-icon" data-size={size} />;
  }
  return <Glyph aria-label={label} className="ps-icon" data-size={size} role="img" />;
};
