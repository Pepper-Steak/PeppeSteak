import type { ReactElement } from "react";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Button } from "../../ui/Button/Button.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { ReadyHome } from "./borrowerHomeSections.tsx";
import type { BorrowerHomeProps } from "./borrowerHomeTypes.ts";

const copy = {
  emptyOwner: "表示できる持ち主がありません。",
  home: "借り手のホーム",
  loading: "ホームを読み込んでいます。",
  retry: "再試行",
} as const;

const ErrorNotice = ({
  message,
  onRetry,
}: {
  readonly message: string;
  readonly onRetry: () => void;
}): ReactElement => (
  <Notice
    actions={
      <Button onClick={onRetry} variant="on-tint">
        {copy.retry}
      </Button>
    }
    title={message}
    tone="error"
  />
);

const ScreenBody = (props: BorrowerHomeProps): ReactElement => {
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "no-owner") {
    return <Notice title={copy.emptyOwner} tone="note" />;
  }
  if (props.state === "failed") {
    return <ErrorNotice message={props.message} onRetry={props.onRetry} />;
  }
  return <ReadyHome {...props} />;
};

export const BorrowerHomePresentational = (props: BorrowerHomeProps): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.home}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
