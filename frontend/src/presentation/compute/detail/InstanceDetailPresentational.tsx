import type { ReactElement } from "react";
import { ConsolePagePresentational } from "../../app/ConsolePagePresentational.tsx";
import { Button } from "../../ui/Button/Button.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { InstanceDetailActions } from "./InstanceDetailActions.tsx";
import { instanceDetailCopy as copy } from "./instanceDetailCopy.ts";
import type { InstanceDetailState } from "./instanceDetailTypes.ts";

const ScreenBody = (props: InstanceDetailState): ReactElement => {
  if (props.state === "no-owner") {
    return <Notice title={copy.emptyOwner} tone="note" />;
  }
  if (props.state === "loading") {
    return <Notice title={copy.loading} tone="note" />;
  }
  if (props.state === "error") {
    return (
      <Notice
        actions={
          <Button onClick={props.onRetry} variant="on-tint">
            {copy.errorRetry}
          </Button>
        }
        title={props.message}
        tone="error"
      />
    );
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
