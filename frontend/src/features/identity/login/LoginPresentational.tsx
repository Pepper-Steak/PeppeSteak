import type { ReactElement } from "react";
import { Button, ButtonLink } from "../../../components/ui/Button/Button.tsx";
import { Notice } from "../../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import "../../../shell/app.css";

interface LoginActions {
  readonly busy: boolean;
  readonly introductionTo?: string | undefined;
  readonly onRecheck: () => void;
  readonly onGoogle?: (() => void) | undefined;
  readonly onGitHub?: (() => void) | undefined;
}

type LoginProps = LoginActions &
  (
    | { readonly state: "normal" }
    | { readonly state: "session" }
    | { readonly state: "unregistered" }
    | { readonly state: "excluded" }
  );

const loginLead = "貸し手に登録されたアカウントで入ります";
const firstLogin = "はじめての方は、招待リンクから入ってください。メールアドレスは保存しません。";
const loginPending = "Google・GitHub でのログインは準備中です。";

const notices = {
  session: {
    detail: undefined,
    title: "ログインが切れました。ログインすると、開いていた画面に戻ります。",
    tone: "note",
  },
  unregistered: {
    detail:
      "PeppeSteak は招待制です。貸し手から届いた招待リンクを開いて、アカウントを紐付けてください。",
    title: "このアカウントは登録されていません。",
    tone: "error",
  },
  excluded: {
    detail: undefined,
    title: "このアカウントは組織から除外されています。組織の管理者に確認してください。",
    tone: "error",
  },
} as const;

const labels = {
  google: "Google でログイン",
  github: "GitHub でログイン",
  check: "ログイン状態を確認",
  introduction: "紹介ページへ戻る",
  viewIntroduction: "紹介ページを見る",
} as const;

type IntroductionLabel = (typeof labels)["introduction" | "viewIntroduction"];

const introductionLabel = (state: LoginProps["state"]): IntroductionLabel => {
  if (state === "session") {
    return labels.viewIntroduction;
  }
  return labels.introduction;
};

const LoginPresentational = ({
  state,
  busy,
  introductionTo,
  onRecheck,
  onGoogle,
  onGitHub,
}: LoginProps): ReactElement => (
  <main className="ps-standalone">
    <PageHeader title="ログイン" />
    {state === "normal" && <Text variant="muted">{loginLead}</Text>}
    {state !== "normal" && (
      <Notice title={notices[state].title} tone={notices[state].tone}>
        {notices[state].detail}
      </Notice>
    )}
    <Stack gap="small">
      <Button disabled={onGoogle === undefined} onClick={onGoogle} variant="primary">
        {labels.google}
      </Button>
      <Button disabled={onGitHub === undefined} onClick={onGitHub}>
        {labels.github}
      </Button>
      <Button busy={busy} onClick={onRecheck} variant="text">
        {labels.check}
      </Button>
      {onGoogle === undefined && onGitHub === undefined && (
        <Text variant="muted">{loginPending}</Text>
      )}
      <Text variant="muted">{firstLogin}</Text>
      {introductionTo !== undefined && (
        <ButtonLink to={introductionTo} variant="text">
          {introductionLabel(state)}
        </ButtonLink>
      )}
    </Stack>
  </main>
);

export { LoginPresentational };
