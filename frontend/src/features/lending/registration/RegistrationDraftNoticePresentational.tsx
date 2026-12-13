import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { assertNever } from "../../../lib/assertNever.ts";
import type { RegistrationDraftNotice } from "./registrationDraftNotice.ts";

const continueLabel = "入力を続ける";
const discardLabel = "下書きを捨てて移動";
const discardWarning = "移動すると、入力が消えます。";
const keepLabel = "下書きを残して移動";
const keepWarning = "貸出条件だけを下書きに残せます。相手のメモは残りません。";
const savedAtLabel = "保存日時: ";
const clearLabel = "下書きを消す";

const DraftNotice = ({
  draft,
}: {
  readonly draft: RegistrationDraftNotice;
}): ReactElement | undefined => {
  switch (draft.kind) {
    case "none":
      return undefined;
    case "leaving":
      return (
        <Notice
          actions={
            <Stack>
              <Button onClick={draft.onContinue}>{continueLabel}</Button>
              {draft.onKeepAndLeave !== undefined && (
                <Button onClick={draft.onKeepAndLeave}>{keepLabel}</Button>
              )}
              <Button onClick={draft.onDiscardAndLeave}>{discardLabel}</Button>
            </Stack>
          }
          title="画面を離れますか？"
          tone="warn"
        >
          {draft.onKeepAndLeave === undefined && discardWarning}
          {draft.onKeepAndLeave !== undefined && keepWarning}
        </Notice>
      );
    case "restored":
      return (
        <Notice
          actions={<Button onClick={draft.onClear}>{clearLabel}</Button>}
          title="入力の下書きを復元しました。"
          tone="note"
        >
          {savedAtLabel}
          <DateTime now={draft.now} value={draft.savedAt} />
        </Notice>
      );
    default:
      return assertNever(draft, "下書きの状態");
  }
};

export { DraftNotice as RegistrationDraftNoticePresentational };
