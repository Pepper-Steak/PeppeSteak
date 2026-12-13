import type { ReactElement } from "react";
import { Button } from "../../../components/ui/Button/Button.tsx";
import { Section } from "../../../components/ui/Card/Card.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { assertNever } from "../../../lib/assertNever.ts";
import { handOver, oneTime } from "./registrationFields.ts";
import type { LinkProps, ViewState } from "./registrationTypes.ts";

const copyLabel = "リンクをコピー";
const registerLabel = "借り手を登録";
const retryLabel = "貸出だけやり直す";
const findUserLabel = "利用者の一覧を確認する";
const findLendingLabel = "貸出の一覧を確認する";
const expiration = "失効日時";

const InviteLink = ({ invitationUrl, expiresAt, onCopy }: LinkProps): ReactElement => (
  <Section title="招待リンク">
    <Stack>
      <Text variant="code">{invitationUrl}</Text>
      <Text>{`${expiration}: ${expiresAt}`}</Text>
      <Text variant="muted">{oneTime}</Text>
      <Text variant="muted">{handOver}</Text>
      <Button onClick={onCopy}>{copyLabel}</Button>
    </Stack>
  </Section>
);

const RegistrationResult = ({
  state,
  busy,
}: {
  readonly state: ViewState;
  readonly busy: boolean;
}): ReactElement => {
  switch (state.kind) {
    case "editing":
      return (
        <Button busy={busy} onClick={state.onRegister} variant="primary">
          {registerLabel}
        </Button>
      );
    case "complete":
      return (
        <Stack>
          <Notice title="借り手を登録し、貸出を作成しました。" tone="success" />
          <InviteLink {...state.link} />
        </Stack>
      );
    case "lending-rejected":
      return (
        <Stack>
          <Notice title="招待は発行済みです。入力を直し、貸出だけやり直してください。" tone="error">
            {state.reason}
          </Notice>
          <InviteLink {...state.link} />
          <Button busy={busy} onClick={state.onRetry}>
            {retryLabel}
          </Button>
        </Stack>
      );
    case "verify-lending":
      return (
        <Stack>
          <Notice
            title="貸出の結果は確認できませんでした。再試行の前に貸出の一覧を確認してください。"
            tone="warn"
          />
          <InviteLink {...state.link} />
          <Button onClick={state.onFindLending}>{findLendingLabel}</Button>
        </Stack>
      );
    case "verify-user":
      return (
        <Stack>
          <Notice
            title="登録の結果は確認できませんでした。再試行の前に利用者の一覧を確認してください。"
            tone="warn"
          />
          <Button onClick={state.onFindUser}>{findUserLabel}</Button>
        </Stack>
      );
    default:
      return assertNever(state, "登録の状態");
  }
};

export { RegistrationResult as RegistrationResultPresentational };
