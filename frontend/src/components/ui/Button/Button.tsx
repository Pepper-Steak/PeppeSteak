import type { MouseEvent, ReactElement, ReactNode } from "react";
import { Link } from "react-router";
import "./Button.css";

const Spinner = ({ busy }: { readonly busy: boolean }): ReactElement | undefined => {
  if (!busy) {
    return undefined;
  }
  return <span aria-hidden="true" className="ps-button__spinner" />;
};

const buttonType = (shouldSubmit: boolean): "submit" | "button" => {
  if (shouldSubmit) {
    return "submit";
  }
  return "button";
};

/**
 * - primary: 画面でいちばん大事な操作。1画面に1つ。
 * - secondary: 画面や領域全体への操作。on-tint は色の付いた帯の上で使う。
 * - text: 見る・移る・コピーする。danger-text: 取り消せない操作の入口。
 * - danger: 確認パネルの中の、取り消せない操作の確定だけ。
 */
export type ButtonVariant = "primary" | "secondary" | "on-tint" | "text" | "danger" | "danger-text";
export type ButtonSize = "default" | "compact";

export interface ButtonProps {
  readonly children: ReactNode;
  readonly "aria-label"?: string | undefined;
  readonly variant?: ButtonVariant | undefined;
  readonly size?: ButtonSize | undefined;
  /**
   * 受け付けた処理の結果待ち。押しても何もしない（送信のボタンでも form を送らない）。
   * 押せないことは読み上げにも伝えるが、フォーカスは外さない。
   */
  readonly shouldWrapLabel?: boolean | undefined;
  readonly busy?: boolean | undefined;
  /** 名前の入力で確定する操作など、押せない理由が画面に出ている場合だけ使う。 */
  readonly disabled?: boolean | undefined;
  /** compact の絞り込みチップで、選んでいるかどうか。 */
  readonly pressed?: boolean | undefined;
  readonly submit?: boolean | undefined;
  readonly onClick?: (() => void) | undefined;
}

export const Button = ({
  children,
  "aria-label": ariaLabel,
  variant = "secondary",
  size = "default",
  busy = false,
  shouldWrapLabel = true,
  disabled = false,
  pressed,
  submit = false,
  onClick,
}: ButtonProps): ReactElement => {
  const handleClick = (event: MouseEvent<HTMLButtonElement>): void => {
    if (busy) {
      event.preventDefault();
      return;
    }
    onClick?.();
  };
  return (
    <button
      aria-label={ariaLabel}
      aria-busy={busy}
      aria-disabled={busy}
      aria-pressed={pressed}
      className="ps-button"
      data-wrap-label={shouldWrapLabel}
      data-size={size}
      data-variant={variant}
      // biome-ignore lint/nursery/noDisabledAttribute: 無効時はブラウザ標準の操作・送信の制御を使う。
      disabled={disabled}
      onClick={handleClick}
      type={buttonType(submit)}
    >
      <Spinner busy={busy} />
      {children}
    </button>
  );
};

export interface ButtonLinkProps {
  readonly children: ReactNode;
  /** アプリ内の移動先（/console からの相対）。 */
  readonly to: string;
  /** 取り消せない操作は移動ではなく、その場の確認を開くので選べない。 */
  readonly variant?: Exclude<ButtonVariant, "danger" | "danger-text"> | undefined;
  readonly size?: ButtonSize | undefined;
}

/** 見た目はボタンで、中身は画面の移動。押すと別の画面へ移るものはこれを使う。 */
export const ButtonLink = ({
  children,
  to,
  variant = "secondary",
  size = "default",
}: ButtonLinkProps): ReactElement => (
  <Link className="ps-button" data-size={size} data-variant={variant} to={to}>
    {children}
  </Link>
);
