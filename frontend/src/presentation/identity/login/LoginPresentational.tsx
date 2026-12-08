import type { ReactElement } from "react";
import { Button } from "../../ui/Button/Button.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { PageHeader } from "../../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../ui/Stack/Stack.tsx";
import "../../app/app.css";

interface LoginActions {
  readonly busy: boolean;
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

const notices = {
  normal: { title: "PeppeSteak を利用するにはログインしてください。", tone: "note" },
  session: {
    title: "ログインが切れました。ログインすると、開いていた画面に戻ります。",
    tone: "note",
  },
  unregistered: {
    title: "このアカウントは登録されていません。別のアカウントを使うか、貸し手に確認してください。",
    tone: "error",
  },
  excluded: {
    title: "このアカウントは組織から除外されています。組織の管理者に確認してください。",
    tone: "error",
  },
} as const;

const labels = {
  google: "Google でログイン",
  github: "GitHub でログイン",
  check: "ログイン状態を確認",
};

const LoginPresentational = ({
  state,
  busy,
  onRecheck,
  onGoogle,
  onGitHub,
}: LoginProps): ReactElement => (
  <main className="ps-standalone">
    <PageHeader title="ログイン" />
    <Notice title={notices[state].title} tone={notices[state].tone} />
    {onGoogle === undefined && onGitHub === undefined && (
      <Notice title="Google・GitHub でのログインは準備中です。" tone="note" />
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
    </Stack>
  </main>
);

export { LoginPresentational };
