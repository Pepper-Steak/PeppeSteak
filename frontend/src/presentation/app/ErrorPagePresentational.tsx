import type { ReactElement } from "react";
import { ButtonLink } from "../ui/Button/Button.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../ui/Stack/Stack.tsx";
import { Text } from "../ui/Text/Text.tsx";
import "./app.css";

const text = {
  forbidden: {
    action: "ホームへ",
    body: "このページを見る権限がありません。",
    title: "このページは見られません",
  },
  forbiddenContact: {
    lender: "必要なら貸し手に相談してください。",
    organizationAdmin: "必要なら組織の管理者に相談してください。",
  },
  notfound: {
    action: "ホームへ",
    body: "削除されたか、URL が間違っている可能性があります。",
    title: "ページが見つかりません",
  },
  notfoundOwnerSwitch:
    "ほかの持ち主のものなら、メニューの「持ち主」を切り替えると見られることがあります。",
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

/** 状態ごとの本文に、相談先や持ち主の切り替えの案内を足す。 */
const bodyText = (props: ErrorPagePresentationalProps): string => {
  const { body } = text[props.kind];
  if (props.kind === "forbidden" && props.contact !== "none") {
    return `${body}${text.forbiddenContact[props.contact]}`;
  }
  if (props.kind === "notfound" && props.ownerSwitchable) {
    return `${body}${text.notfoundOwnerSwitch}`;
  }
  return body;
};

/**
 * 403 で案内する相談先。コンテナが Problem の `code` から決める。
 * `auth.owner_required` は貸し手、`organization.admin_required` は組織の管理者。
 * 貸し手自身が見る場合や、相談しても解決しない拒否（`request.cross_origin` など）は `none`。
 */
export type ErrorPageForbiddenContact = "lender" | "organizationAdmin" | "none";

/** screens.md の「エラー画面」の `kind`。戻り先はコンテナが決めて渡す。 */
export type ErrorPagePresentationalProps =
  | { readonly kind: "session"; readonly loginTo: string }
  | {
      readonly kind: "forbidden";
      readonly homeTo: string;
      readonly contact: ErrorPageForbiddenContact;
    }
  | {
      readonly kind: "notfound";
      readonly homeTo: string;
      /** 持ち主の切り替えがある借り手の画面でだけ true にする。 */
      readonly ownerSwitchable: boolean;
    };

/**
 * API の 401・403・404 を受けて出すエラー画面。
 * 予期しない例外の受け皿（RouteErrorPresentational）とは別の画面。
 */
export const ErrorPagePresentational = (props: ErrorPagePresentationalProps): ReactElement => {
  const { action, title } = text[props.kind];
  return (
    <main className="ps-standalone">
      <PageHeader title={title} />
      <Stack>
        <Text>{bodyText(props)}</Text>
        <ButtonLink to={destination(props)} variant="primary">
          {action}
        </ButtonLink>
      </Stack>
    </main>
  );
};
