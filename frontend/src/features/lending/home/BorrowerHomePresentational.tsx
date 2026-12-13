import type { ReactElement } from "react";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { ReadyHome } from "./borrowerHomeSections.tsx";
import type { BorrowerHomeProps } from "./borrowerHomeTypes.ts";

const copy = {
  home: "借り手のホーム",
  loading: "ホームを読み込んでいます。",
} as const;

const ScreenBody = (props: BorrowerHomeProps): ReactElement => {
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "failed") {
    return props.feedback;
  }
  return <ReadyHome {...props} />;
};

export const BorrowerHomePresentational = (props: BorrowerHomeProps): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={copy.home}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
