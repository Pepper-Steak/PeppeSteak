import { type ReactElement, type ReactNode, useId } from "react";
import { Heading } from "../Text/Text.tsx";
import "./Card.css";

export interface SectionProps {
  readonly title: string;
  readonly techName?: string | undefined;
  readonly description?: string | undefined;
  /** 見出しの右に置く、セクション全体への操作（例: すべて見る）。 */
  readonly actions?: ReactNode | undefined;
  readonly children: ReactNode;
}

/** 見出し付きのまとまり。見出しの id で、まとまりの名前を見出しにつなぐ。 */
export const Section = ({
  title,
  techName,
  description,
  actions,
  children,
}: SectionProps): ReactElement => {
  const headingId = useId();
  return (
    <section aria-labelledby={headingId} className="ps-section">
      <div className="ps-section__head">
        <Heading id={headingId} level={2} techName={techName}>
          {title}
        </Heading>
        {actions}
      </div>
      {description !== undefined && <p className="ps-section__description">{description}</p>}
      {children}
    </section>
  );
};

export type CardVariant = "default" | "list";

export interface CardProps {
  readonly children: ReactNode;
  /** list は CardRow を並べる一覧。余白は行の側で持つ。 */
  readonly variant?: CardVariant | undefined;
}

export const Card = ({ children, variant = "default" }: CardProps): ReactElement => (
  <div className="ps-card" data-variant={variant}>
    {children}
  </div>
);

export interface CardRowProps {
  readonly children: ReactNode;
  readonly selected?: boolean | undefined;
}

export const CardRow = ({ children, selected = false }: CardRowProps): ReactElement => (
  <div className="ps-card__row" data-selected={selected}>
    {children}
  </div>
);
