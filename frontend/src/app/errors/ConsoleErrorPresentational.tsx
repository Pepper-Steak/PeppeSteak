import type { ReactElement } from "react";
import { Button, ButtonLink } from "../../components/ui/Button/Button.tsx";
import { Notice } from "../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../components/ui/PageHeader/PageHeader.tsx";
import "../../shell/app.css";

type Props =
  | { readonly kind: "session"; readonly onLogin: () => void }
  | {
      readonly kind: "forbidden" | "notfound";
      readonly backTo: string;
      readonly backLabel: string;
      readonly detail?: string | undefined;
    };

const copy = {
  forbidden: {
    detail: "この画面を開く権限がありません。必要な場合は貸し手に相談してください。",
    title: "このページは見られません",
  },
  notfound: {
    detail: "ホームから開き直すか、URL を確認してください。",
    title: "ページが見つかりません",
  },
  session: { detail: "ログインし直すと、開いていた画面に戻れます。", title: "ログインが必要です" },
};
const loginLabel = "ログインし直す";

const ErrorAction = (props: Props): ReactElement => {
  if (props.kind === "session") {
    return (
      <Button onClick={props.onLogin} variant="primary">
        {loginLabel}
      </Button>
    );
  }
  return <ButtonLink to={props.backTo}>{props.backLabel}</ButtonLink>;
};

const errorDetail = (props: Props): string => {
  const defaultDetail = copy[props.kind].detail;
  if (props.kind === "session") {
    return defaultDetail;
  }
  return props.detail ?? defaultDetail;
};

export const ConsoleErrorPresentational = (props: Props): ReactElement => {
  const { title } = copy[props.kind];
  return (
    <main className="ps-standalone">
      <PageHeader title={title} />
      <Notice title={errorDetail(props)} tone="error" />
      <ErrorAction {...props} />
    </main>
  );
};
