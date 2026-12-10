import type { ReactElement } from "react";
import { UsageGuidePresentational } from "../lending/guide/UsageGuidePresentational.tsx";
import { useConsoleScope } from "./consoleScope.ts";

const BorrowerGuideContainer = (): ReactElement => {
  const { ownerLabel } = useConsoleScope();
  return <UsageGuidePresentational audience="borrower" ownerLabel={ownerLabel} />;
};

const LenderGuideContainer = (): ReactElement => <UsageGuidePresentational audience="lender" />;

export { BorrowerGuideContainer, LenderGuideContainer };
