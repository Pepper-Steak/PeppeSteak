import type { ReactElement } from "react";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { ReadyHome } from "./borrowerHomeSections.tsx";
import type { BorrowerHomeProps } from "./borrowerHomeTypes.ts";

const copy = {
  emptyOwner: "表示できる持ち主がありません。",
  home: "借り手のホーム",
  loading: "ホームを読み込んでいます。",
} as const;

const ScreenBody = (props: BorrowerHomeProps): ReactElement => {
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "no-owner") {
    return <Notice title={copy.emptyOwner} tone="note" />;
  }
  if (props.state === "failed") {
    return <ApiReadFeedback errors={props.errors} onRetry={props.onRetry} title={props.message} />;
  }
  return <ReadyHome {...props} />;
};

export const BorrowerHomePresentational = (props: BorrowerHomeProps): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.home}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
