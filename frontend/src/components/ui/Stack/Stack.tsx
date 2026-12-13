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

export type ColumnsWidth = "card" | "compact";

export interface ColumnsProps {
  readonly children: ReactNode;
  /** 1列の最小の幅。card はカード、compact は使用量のような小さな値。 */
  readonly width?: ColumnsWidth | undefined;
}

/** 同じ幅の列に並べる。入りきらなければ列を減らし、狭い画面では1列になる。 */
export const Columns = ({ children, width = "card" }: ColumnsProps): ReactElement => (
  <div className="ps-columns" data-width={width}>
    {children}
  </div>
);
