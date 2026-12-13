import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Card, Section } from "../../../components/ui/Card/Card.tsx";
import { ConfirmPanel } from "../../../components/ui/ConfirmPanel/ConfirmPanel.tsx";
import { DateTime } from "../../../components/ui/DateTime/DateTime.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { googleText } from "./organizationLabels.ts";
import type { Organization, WithdrawalState } from "./organizationTypes.ts";
import "./Organization.css";

const waitingBody = "承認されるまで、組織の VM の作成とメンバーの招待はできません。";
const withdrawLabel = "申請を取り下げ";
const appliedLabel = "申請した日時";
const googleLabel = "Google の扱い（希望）";
const purposeLabel = "目的";

interface PendingApplicationProps {
  readonly organization: Organization;
  readonly withdrawal: WithdrawalState;
  readonly now: Date;
}

const WithdrawalConfirm = ({
  organization,
  withdrawal,
}: {
  readonly organization: Organization;
  readonly withdrawal: WithdrawalState;
}): ReactElement | undefined => {
  if (!withdrawal.confirming) {
    return undefined;
  }
  return (
    <ConfirmPanel
      busy={withdrawal.busy}
      confirmLabel="取り下げる"
      facts={[
        { detail: `${organization.name} の申請`, lost: true, term: "消えるもの" },
        { detail: "もう一度申請できます", term: "その後" },
      ]}
      onCancel={withdrawal.onCancel}
      onConfirm={withdrawal.onConfirm}
      title={`${organization.name} の申請を取り下げますか`}
    />
  );
};

const WithdrawalError = ({
  message,
}: {
  readonly message: string | undefined;
}): ReactElement | undefined => {
  if (message === undefined) {
    return undefined;
  }
  return (
    <Notice title="取り下げられませんでした" tone="error">
      {message}
    </Notice>
  );
};

const PendingApplicationPresentational = ({
  organization,
  withdrawal,
  now,
}: PendingApplicationProps): ReactElement => (
  <Section title="申請中">
    <Stack>
      <Notice title={`${organization.name} の申請は、貸し手の承認待ちです`} tone="note">
        {waitingBody}
      </Notice>
      <WithdrawalError message={withdrawal.error} />
      <Card>
        <Stack>
          <dl className="ps-organization__facts">
            <dt>{appliedLabel}</dt>
            <dd>
              <DateTime now={now} value={new Date(organization.createdAt)} />
            </dd>
            <dt>{purposeLabel}</dt>
            <dd>
              <Text>{organization.purpose ?? ""}</Text>
            </dd>
            <dt>{googleLabel}</dt>
            <dd>
              <Text>{googleText(organization.googleAccounts)}</Text>
            </dd>
          </dl>
          <Button onClick={withdrawal.onWithdraw} variant="danger-text">
            {withdrawLabel}
          </Button>
        </Stack>
      </Card>
      <WithdrawalConfirm organization={organization} withdrawal={withdrawal} />
    </Stack>
  </Section>
);

export { PendingApplicationPresentational };
