import type { ReactElement } from "react";
import type { BorrowerLending } from "../../../api/lending.ts";
import { ApiErrorRedirect } from "../../../shell/errors/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../../shell/errors/apiErrorRoute.ts";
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
