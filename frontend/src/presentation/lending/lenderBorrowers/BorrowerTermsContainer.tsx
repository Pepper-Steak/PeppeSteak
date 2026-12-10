import type { ReactElement } from "react";
import type { BorrowerLending } from "../../../application/lending/lenderBorrowers.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { BorrowerTermsEditor } from "./BorrowerTermsEditor.tsx";
import { useBorrowerTermsEditor } from "./useBorrowerTermsEditor.ts";

const BorrowerTermsContainer = ({
  lending,
}: {
  readonly lending: BorrowerLending;
}): ReactElement => {
  const editor = useBorrowerTermsEditor(lending);
  if (editor.failure !== undefined && apiErrorRoute(editor.failure, "/") !== undefined) {
    return <ApiErrorRedirect failure={editor.failure} />;
  }
  return <BorrowerTermsEditor editor={editor} />;
};

export { BorrowerTermsContainer };
