import type { ReactElement } from "react";
import "./Avatar.css";

interface AvatarProps {
  readonly description: string;
  readonly src: string;
}

const intrinsicSize = 44;

/** アカウントを確認するときに、表示名と並べて使う画像。 */
const Avatar = ({ description, src }: AvatarProps): ReactElement => (
  // biome-ignore lint/performance/noImgElement: Vite で外部画像の読み込みに標準 HTML を使う。
  <img
    alt={description}
    className="ps-avatar"
    height={intrinsicSize}
    referrerPolicy="no-referrer"
    src={src}
    width={intrinsicSize}
  />
);

export { Avatar };
