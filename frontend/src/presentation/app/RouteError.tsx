import type { ReactElement } from "react";
import { useRouteError } from "react-router";
import { Button, ButtonLink } from "../ui/Button/Button.tsx";
import { Notice } from "../ui/Notice/Notice.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../ui/Stack/Stack.tsx";
import { Text } from "../ui/Text/Text.tsx";
import "./app.css";

const text = {
  body: "再読み込みしても直らないときは、ホームから開き直してください。",
  home: "ホームへ戻る",
  reload: "再読み込み",
  title: "画面を表示できませんでした",
  what: "予期しない問題が起きました",
} as const;

const reload = (): void => globalThis.location.reload();

/** 開発サーバーでだけ、原因を画面に出す。本番では利用者に内部の情報を見せない。 */
const DevDetail = ({ error }: { readonly error: unknown }): ReactElement | null => {
  if (!import.meta.env.DEV) {
    return null;
  }
  return <Text variant="code">{String(error)}</Text>;
};

/**
 * 画面の描画や読み込みで、予期しない例外が起きたときの受け皿。
 * 401・403・404 の「エラー画面」（screens.md）は API の土台で別に作る。
 */
export const RouteError = (): ReactElement => {
  const error = useRouteError();
  return (
    <main className="ps-standalone">
      <PageHeader title={text.title} />
      <Stack>
        <Notice
          actions={
            <Button onClick={reload} variant="on-tint">
              {text.reload}
            </Button>
          }
          title={text.what}
          tone="error"
        >
          {text.body}
        </Notice>
        <ButtonLink to="/" variant="text">
          {text.home}
        </ButtonLink>
        <DevDetail error={error} />
      </Stack>
    </main>
  );
};
