import type { ReactElement } from "react";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { ConsolePagePresentational } from "../../../shell/ConsolePagePresentational.tsx";
import { InstanceDetailActions } from "./InstanceDetailActions.tsx";
import { instanceDetailCopy as copy } from "./instanceDetailCopy.ts";
import type { InstanceDetailState } from "./instanceDetailTypes.ts";

const ScreenBody = (props: InstanceDetailState): ReactElement => {
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "error") {
    return props.feedback;
  }
  return <InstanceDetailActions {...props} />;
};

const pageTitle = (props: InstanceDetailState): string => {
  if (props.state === "ready") {
    return props.instance.name;
  }
  return copy.pageTitle;
};

export const InstanceDetailPresentational = (props: InstanceDetailState): ReactElement => (
  <ConsolePagePresentational ownerLabel={props.ownerLabel} title={pageTitle(props)}>
    <ScreenBody {...props} />
  </ConsolePagePresentational>
);
