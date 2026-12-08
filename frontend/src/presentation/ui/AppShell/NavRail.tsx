import type { LucideIcon } from "lucide-react";
import { type ChangeEvent, type ReactElement, type ReactNode, useId } from "react";
import { NavLink } from "react-router";
import { Icon } from "../Icon/Icon.tsx";
import "../base/base.css";
import "./AppShell.css";

import { canSwitchOwner } from "./ownerSwitch.ts";

/** 数字だけでは何の件数か分からないので、読み上げには「要対応 2 件」のように言葉を添える。 */
const Count = ({ count }: { readonly count: NavCount }): ReactElement => (
  <span className="ps-nav__count">
    <span aria-hidden="true">{count.value}</span>
    <span className="ps-visually-hidden">{`（${count.label} ${String(count.value)} 件）`}</span>
  </span>
);

const OwnerSwitcher = ({
  owner,
}: {
  readonly owner: NavOwnerSwitch | undefined;
}): ReactElement | undefined => {
  const id = useId();
  if (owner === undefined || !canSwitchOwner(owner.options.length)) {
    return undefined;
  }
  const handleChange = (event: ChangeEvent<HTMLSelectElement>): void =>
    owner.onChange(event.target.value);
  return (
    <div className="ps-nav__owner">
      <label htmlFor={id}>{owner.label}</label>
      <select id={id} onChange={handleChange} value={owner.value}>
        {owner.options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </div>
  );
};

export interface NavCount {
  readonly value: number;
  /** 何の件数か（例: 要対応）。 */
  readonly label: string;
}

export interface NavItem {
  readonly to: string;
  readonly label: string;
  readonly icon: LucideIcon;
  /** 要対応の件数など。0 のときは出さない。 */
  readonly count?: NavCount | undefined;
  /** ホームなど、下の階層で光らせない項目。 */
  readonly end?: boolean | undefined;
}

export interface NavOwnerSwitch {
  /** 例: 表示する持ち主 */
  readonly label: string;
  readonly value: string;
  readonly options: readonly { readonly value: string; readonly label: string }[];
  readonly onChange: (value: string) => void;
}

export interface NavRailProps {
  readonly brand: string;
  readonly label: string;
  readonly items: readonly NavItem[];
  /** 持ち主が2つ以上のときだけ出る。 */
  readonly owner?: NavOwnerSwitch | undefined;
  /** 利用者名・料金など、広い画面だけに表示する情報。 */
  readonly footerInfo?: ReactNode | undefined;
  /** ログアウトなどの操作。狭い画面でも表示する。 */
  readonly footer?: ReactNode | undefined;
}

export const NavRail = ({
  brand,
  label,
  items,
  owner,
  footer,
  footerInfo,
}: NavRailProps): ReactElement => (
  <nav aria-label={label} className="ps-nav">
    <span className="ps-nav__brand">{brand}</span>
    <OwnerSwitcher owner={owner} />
    <ul className="ps-nav__list">
      {items.map((item) => (
        <li key={item.to}>
          <NavLink className="ps-nav__item" end={item.end ?? false} to={item.to}>
            <Icon icon={item.icon} />
            {item.label}
            {item.count !== undefined && item.count.value > 0 && <Count count={item.count} />}
          </NavLink>
        </li>
      ))}
    </ul>
    <div className="ps-nav__foot">
      {footerInfo !== undefined && <div className="ps-nav__foot-info">{footerInfo}</div>}
      {footer !== undefined && <div className="ps-nav__foot-actions">{footer}</div>}
    </div>
  </nav>
);
