import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { a11yViolations } from "../testing/a11y.ts";
import { DataTable } from "./DataTable.tsx";

afterEach(cleanup);

interface Vm {
  readonly name: string;
  readonly cpu: number;
}

const vmKey = (vm: Vm): string => vm.name;

const rows: readonly Vm[] = [{ cpu: 2, name: "web-01" }];

const renderTable = (): HTMLElement =>
  render(
    <DataTable
      caption="VM の一覧"
      columns={[
        { cell: (vm: Vm): string => vm.name, header: "名前", key: "name" },
        { align: "end", cell: (vm: Vm): number => vm.cpu, header: "CPU", key: "cpu" },
      ]}
      rowKey={vmKey}
      rows={rows}
    />,
  ).container;

describe("DataTable", () => {
  it("狭い画面でも列の名前が分かるよう、各セルに列の名前を持つ", () => {
    renderTable();
    const table = screen.getByRole("table", { name: "VM の一覧" });
    const cells = table.querySelectorAll("td");
    expect(Array.from(cells, (cell) => cell.getAttribute("data-label"))).toStrictEqual([
      "名前",
      "CPU",
    ]);
  });

  it("見た目を変えても表として読まれるよう、役割を明示する", async () => {
    const container = renderTable();
    const table = screen.getByRole("table", { name: "VM の一覧" });
    expect(table.getAttribute("role")).toBe("table");
    expect(
      within(table)
        .getAllByRole("columnheader")
        .map((th) => th.textContent),
    ).toStrictEqual(["名前", "CPU"]);
    expect(
      within(table)
        .getAllByRole("cell")
        .map((td) => td.textContent),
    ).toStrictEqual(["web-01", "2"]);
    expect(await a11yViolations(container)).toStrictEqual([]);
  });
});
