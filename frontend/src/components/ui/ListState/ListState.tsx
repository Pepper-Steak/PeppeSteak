import type { ReactElement, ReactNode } from "react";
import { Button } from "../Button/Button.tsx";
import { Notice } from "../Notice/Notice.tsx";
import "./ListState.css";

const retryLabel = "もう一度読み込む";
const skeletonRows = ["first", "second", "third"] as const;

const Loading = ({ label }: { readonly label: string }): ReactElement => (
  <div aria-busy="true" aria-label={label} className="ps-skeleton" role="status">
    {skeletonRows.map((key) => (
      <div aria-hidden="true" className="ps-skeleton__row" key={key}>
        <span />
        <span />
        <span />
      </div>
    ))}
  </div>
);

const Empty = ({ empty }: { readonly empty: ListEmpty }): ReactElement => (
  <div className="ps-empty">
    <p className="ps-empty__title">{empty.title}</p>
    <p className="ps-empty__body">{empty.body}</p>
    {empty.action}
  </div>
);

const Failed = ({ error }: { readonly error: ListError }): ReactElement => (
  <Notice
    actions={
      <Button onClick={error.onRetry} variant="on-tint">
        {retryLabel}
      </Button>
    }
    title={error.message}
    tone="error"
  />
);

export type ListStatus = "loading" | "empty" | "error" | "ready";

export interface ListEmpty {
  /** 何がないか（例: まだ VM はありません）。 */
  readonly title: string;
  /** 何ができるようになるか、を1文で。 */
  readonly body: string;
  /** 最初の1つを作るボタン。 */
  readonly action?: ReactNode | undefined;
}

export interface ListError {
  readonly message: string;
  readonly onRetry: () => void;
}

export type ListContent<Content> =
  | { readonly status: "loading" }
  | { readonly status: "empty" }
  | ({ readonly status: "error" } & ListError)
  | ({ readonly status: "ready" } & Content);

export interface ListStateProps {
  readonly status: ListStatus;
  readonly loadingLabel: string;
  readonly empty: ListEmpty;
  readonly error: ListError;
  /** ready のときの中身。 */
  readonly children: ReactNode;
}

/** 一覧の4つの状態（読み込み中・空・失敗・ふつう）を同じ形で出す。 */
export const ListState = ({
  status,
  loadingLabel,
  empty,
  error,
  children,
}: ListStateProps): ReactElement => {
  if (status === "loading") {
    return <Loading label={loadingLabel} />;
  }
  if (status === "empty") {
    return <Empty empty={empty} />;
  }
  if (status === "error") {
    return <Failed error={error} />;
  }
  return <>{children}</>;
};
