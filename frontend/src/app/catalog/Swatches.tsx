import type { ReactElement } from "react";
import { colorRoleNames } from "../../components/ui/tokens/tokens.gen.ts";
import "./swatches.gen.css";
import "./UiCatalog.css";

const Swatch = ({ name }: { readonly name: string }): ReactElement => (
  <li className="ps-catalog__swatch">
    <span className="ps-catalog__chip" data-swatch={name} />
    <code>{`--${name}`}</code>
  </li>
);

/** 色の役割の一覧。見本の色は、tokens.json から生成した swatches.gen.css で役割ごとに当てる。 */
export const Swatches = (): ReactElement => (
  <ul className="ps-catalog__swatches">
    {colorRoleNames.map((name) => (
      <Swatch key={name} name={name} />
    ))}
  </ul>
);
