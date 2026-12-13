import type { ReactElement } from "react";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { BorrowerHomeOverview } from "./BorrowerHomeOverview.tsx";
import { ActiveOperationsSection, VmSection } from "./borrowerHomeActivity.tsx";
import type { BorrowerHomeReadyProps } from "./borrowerHomeTypes.ts";

export const ReadyHome = (props: BorrowerHomeReadyProps): ReactElement => (
  <Stack gap="large">
    <BorrowerHomeOverview
      done={props.done}
      expiry={props.expiry}
      lending={props.lending}
      next={props.next}
      now={props.now}
    />
    <VmSection instances={props.instances} />
    <ActiveOperationsSection operations={props.operations} />
  </Stack>
);
