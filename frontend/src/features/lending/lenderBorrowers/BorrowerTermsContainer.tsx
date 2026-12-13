import type { ReactElement } from "react";
import { ApiErrorRedirect } from "../../../app/errors/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../../app/errors/apiErrorRoute.ts";
import type { BorrowerLending } from "../lenderBorrowers.ts";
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
