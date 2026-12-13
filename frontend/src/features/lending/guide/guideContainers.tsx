import type { ReactElement } from "react";
import { useConsoleScope } from "../../../app/layouts/consoleScope.ts";
import { UsageGuidePresentational } from "./UsageGuidePresentational.tsx";

const BorrowerGuideContainer = (): ReactElement => {
  const { ownerLabel } = useConsoleScope();
  return <UsageGuidePresentational audience="borrower" ownerLabel={ownerLabel} />;
};

const LenderGuideContainer = (): ReactElement => <UsageGuidePresentational audience="lender" />;

export { BorrowerGuideContainer, LenderGuideContainer };
