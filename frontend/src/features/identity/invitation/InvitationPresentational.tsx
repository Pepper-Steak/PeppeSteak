import type { ReactElement } from "react";
import { Button, ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import "../../../shell/app.css";
import { assertNever } from "../../../lib/assertNever.ts";

interface ActiveActions {
  readonly onGoogle: () => void;
  readonly onGitHub: () => void;
}

type InvitationProps =
  | ({ readonly state: "personal" } & ActiveActions)
  | ({ readonly state: "organization" } & ActiveActions)
  | { readonly state: "expired" }
  | { readonly state: "used"; readonly loginTo: string };

const oneUse = "招待リンクは一度だけ使えます。発行から 72 時間で失効します。";
const usedNextStep = "すでに受け入れている場合は、ログイン画面から入れます。";
const login = "ログインへ";
const google = "Google でログイン";
const github = "GitHub でログイン";

const activeText = {
  personal: "個人宛ての招待です。ログインしてアカウントを紐付けます。",
  organization: "組織への招待です。ログインして組織に参加します。",
} as const;

const InvitationBody = (props: InvitationProps): ReactElement => {
  switch (props.state) {
    case "expired":
      return (
        <Notice
          title="招待リンクの有効期限が切れています。招待した人に再発行を依頼してください。"
          tone="error"
        />
      );
    case "used":
      return (
        <Stack>
          <Notice title="この招待リンクはすでに使われています。" tone="note">
            {usedNextStep}
          </Notice>
          <ButtonLink to={props.loginTo}>{login}</ButtonLink>
        </Stack>
      );
    case "personal":
    case "organization":
      return (
        <Stack>
          <Text>{activeText[props.state]}</Text>
          <Text variant="muted">{oneUse}</Text>
          <Button onClick={props.onGoogle} variant="primary">
            {google}
          </Button>
          <Button onClick={props.onGitHub}>{github}</Button>
        </Stack>
      );
    default:
      return assertNever(props, "招待の状態");
  }
};

const InvitationPresentational = (props: InvitationProps): ReactElement => (
  <main className="ps-standalone">
    <PageHeader title="招待の受け入れ" />
    <InvitationBody {...props} />
  </main>
);

export { InvitationPresentational };
