import { ChevronLeft, UserRound } from "lucide-react";
import type { ReactElement, ReactNode } from "react";
import { Link } from "react-router";
import { Icon } from "../Icon/Icon.tsx";
import { Heading } from "../Text/Text.tsx";
import "./PageHeader.css";

export interface PageHeaderBack {
  readonly to: string;
  /** 戻り先の画面の名前（例: VM の一覧）。 */
  readonly label: string;
}

export interface PageHeaderProps {
  readonly title: string;
  readonly techName?: string | undefined;
  /** 今どの持ち主（個人・組織）として見ているか。 */
  readonly owner?: string | undefined;
  readonly back?: PageHeaderBack | undefined;
  /** 画面の主ボタン。primary は1つだけ。 */
  readonly actions?: ReactNode | undefined;
}

export const PageHeader = ({
  title,
  techName,
  owner,
  back,
  actions,
}: PageHeaderProps): ReactElement => (
  <header className="ps-header">
    <div className="ps-header__lead">
      {back !== undefined && (
        <Link className="ps-header__back" to={back.to}>
          <Icon icon={ChevronLeft} size="small" />
          {back.label}
        </Link>
      )}
      {owner !== undefined && (
        <span className="ps-header__owner">
          <Icon icon={UserRound} size="small" />
          {owner}
        </span>
      )}
      <Heading level={1} techName={techName}>
        {title}
      </Heading>
    </div>
    <div className="ps-header__actions">{actions}</div>
  </header>
);
