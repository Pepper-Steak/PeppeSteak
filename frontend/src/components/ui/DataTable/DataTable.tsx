// biome-ignore-all lint/a11y/noRedundantRoles: 720px 以下で display を変えると Safari が表の役割を捨てるため、役割を明示して表として読ませる。
import type { ReactElement, ReactNode } from "react";
import "../base/base.css";
import "./DataTable.css";

export interface DataColumn<Row> {
  readonly key: string;
  readonly header: string;
  readonly cell: (row: Row) => ReactNode;
  /** 数字の列は end（右寄せ・桁をそろえる）。 */
  readonly align?: "start" | "end" | undefined;
}

export interface DataTableProps<Row> {
  /** 表の名前。読み上げで使う（画面には出さない場合も付ける）。 */
  readonly caption: string;
  readonly density?: "default" | "compact" | undefined;
  readonly columns: readonly DataColumn<Row>[];
  readonly rows: readonly Row[];
  readonly rowKey: (row: Row) => string;
}

/**
 * 表。720px 以下では1行ずつのカードになり、各値の前に列の名前が出る。1列目はその行の名前にする。
 * 列の名前は見た目のための写しで、読み上げは列見出し（columnheader）から行う。
 */
export const DataTable = <Row,>({
  caption,
  columns,
  density = "default",
  rows,
  rowKey,
}: DataTableProps<Row>): ReactElement => (
  <div className="ps-table-wrap">
    <table className="ps-table" data-density={density} role="table">
      <caption className="ps-visually-hidden">{caption}</caption>
      <thead role="rowgroup">
        <tr role="row">
          {columns.map((column) => (
            <th
              data-align={column.align ?? "start"}
              key={column.key}
              role="columnheader"
              scope="col"
            >
              {column.header}
            </th>
          ))}
        </tr>
      </thead>
      <tbody role="rowgroup">
        {rows.map((row) => (
          <tr key={rowKey(row)} role="row">
            {columns.map((column) => (
              <td
                data-align={column.align ?? "start"}
                data-label={column.header}
                key={column.key}
                role="cell"
              >
                <div className="ps-table__value">{column.cell(row)}</div>
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  </div>
);
