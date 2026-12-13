import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Stepper } from "../../../components/ui/Stepper/Stepper.tsx";

import type { LendingEndProps } from "./lendingEndProps.ts";

const backLabel = "借り手の一覧へ";
const continueLabel = "進み具合を確認";

const LendingEndPresentational = ({ onBack, view }: LendingEndProps): ReactElement => {
  if (view.kind === "confirm") {
    return (
      <Stack>
        {view.error !== undefined && <Notice title={view.error} tone="error" />}
        <ConfirmPanel
          busy={view.busy}
          confirmLabel="貸出を終了する"
          facts={view.facts}
          headingLevel={2}
          onCancel={onBack}
          onConfirm={view.onConfirm}
          requireName={view.name}
          title="貸出を終了しますか？"
        />
      </Stack>
    );
  }
  if (view.kind === "unavailable") {
    return (
      <Stack>
        <Notice title={view.message} tone="note" />
        <Button onClick={onBack} variant="secondary">
          {backLabel}
        </Button>
      </Stack>
    );
  }
  return (
    <Stack>
      <Section title="終了処理の進み具合">
        <Card>
          <Stepper label="終了処理の進み具合" steps={view.steps} />
        </Card>
      </Section>
      <Notice title={view.message} tone={view.tone}>
        {view.detail}
      </Notice>
      {view.onContinue !== undefined && (
        <Button onClick={view.onContinue} variant="secondary">
          {continueLabel}
        </Button>
      )}
      <Button onClick={onBack} variant="secondary">
        {backLabel}
      </Button>
    </Stack>
  );
};

export { LendingEndPresentational };
