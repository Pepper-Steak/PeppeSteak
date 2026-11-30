import type { ReactElement, ReactNode } from "react";
import "./Stack.css";

export type StackGap = "small" | "default" | "large";

export interface StackProps {
  readonly children: ReactNode;
  readonly gap?: StackGap | undefined;
}

/** 縦に積む。セクションどうしは large、カードの中は default。 */
export const Stack = ({ children, gap = "default" }: StackProps): ReactElement => (
  <div className="ps-stack" data-gap={gap}>
    {children}
  </div>
);

export type RowAlign = "start" | "end" | "between";

export interface RowProps {
  readonly children: ReactNode;
  readonly align?: RowAlign | undefined;
}

/** 横に並べ、入りきらなければ折り返す。 */
export const Row = ({ children, align = "start" }: RowProps): ReactElement => (
  <div className="ps-row" data-align={align}>
    {children}
  </div>
);
