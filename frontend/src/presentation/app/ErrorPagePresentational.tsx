import type { ReactElement } from "react";
import { ButtonLink } from "../ui/Button/Button.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../ui/Stack/Stack.tsx";
import { Text } from "../ui/Text/Text.tsx";
import "./app.css";

const text = {
  forbidden: {
    action: "ホームへ",
    body: "このページを見る権限がありません。必要なら貸し手に相談してください。",
    title: "このページは見られません",
  },
  notfound: {
    action: "ホームへ",
    body: "削除されたか、URL が間違っている可能性があります。ほかの持ち主のものなら、メニューの「持ち主」を切り替えると見られることがあります。",
    title: "ページが見つかりません",
  },
  session: {
    action: "ログイン画面へ",
    body: "しばらく操作がなかったため、ログインが切れました。ログインすると、開いていた画面に戻ります。",
    title: "もう一度ログインしてください",
  },
} as const;

const destination = (props: ErrorPagePresentationalProps): string => {
  if (props.kind === "session") {
    return props.loginTo;
  }
  return props.homeTo;
};

/** screens.md の「エラー画面」の `kind`。戻り先はコンテナが決めて渡す。 */
export type ErrorPagePresentationalProps =
  | { readonly kind: "session"; readonly loginTo: string }
  | { readonly kind: "forbidden"; readonly homeTo: string }
  | { readonly kind: "notfound"; readonly homeTo: string };

/**
 * API の 401・403・404 を受けて出すエラー画面。
 * 予期しない例外の受け皿（RouteErrorPresentational）とは別の画面。
 */
export const ErrorPagePresentational = (props: ErrorPagePresentationalProps): ReactElement => {
  const { action, body, title } = text[props.kind];
  return (
    <main className="ps-standalone">
      <PageHeader title={title} />
      <Stack>
        <Text>{body}</Text>
        <ButtonLink to={destination(props)} variant="primary">
          {action}
        </ButtonLink>
      </Stack>
    </main>
  );
};
