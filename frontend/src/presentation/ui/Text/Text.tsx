import type { ReactElement, ReactNode } from "react";
import "./Text.css";

const headingTag = { 1: "h1", 2: "h2" } as const;

const textTag = (variant: TextVariant): "code" | "span" => {
  if (variant === "code") {
    return "code";
  }
  return "span";
};

export interface HeadingProps {
  readonly children: ReactNode;
  /** 1 は画面の見出し（1画面に1つ。ふつうは PageHeader が出す）、2 はセクションの見出し。 */
  readonly level: 1 | 2;
  readonly id?: string | undefined;
  /** 技術名を小さく添える（例: 公開サービス）。 */
  readonly techName?: string | undefined;
}

export const Heading = ({ children, level, id, techName }: HeadingProps): ReactElement => {
  const Tag = headingTag[level];
  return (
    <Tag className="ps-heading" data-level={level} id={id}>
      {children}
      {techName !== undefined && <span className="ps-tech-name">{`（${techName}）`}</span>}
    </Tag>
  );
};

export type TextVariant = "body" | "small" | "muted" | "strong" | "figure" | "code";

export interface TextProps {
  readonly children: ReactNode;
  readonly variant?: TextVariant | undefined;
}

export const Text = ({ children, variant = "body" }: TextProps): ReactElement => {
  const Tag = textTag(variant);
  return (
    <Tag className="ps-text" data-variant={variant}>
      {children}
    </Tag>
  );
};
