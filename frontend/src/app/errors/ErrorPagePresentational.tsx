import type { ReactElement } from "react";
import { ButtonLink } from "../../components/ui/Button/Button.tsx";
import { PageHeader } from "../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../components/ui/Stack/Stack.tsx";
import { Text } from "../../components/ui/Text/Text.tsx";
import "../../shell/app.css";

const text = {
  back: {
    borrowers: "借り手の一覧へ",
    home: "ホームへ",
    vmList: "VM の一覧へ",
  },
  forbidden: {
    body: "このページを見る権限がありません。",
    title: "このページは見られません",
  },
  forbiddenContact: {
    lender: "必要なら貸し手に相談してください。",
    orgAdmin: "必要なら組織の管理者に相談してください。",
  },
  notfound: {
    body: "削除されたか、URL が間違っている可能性があります。",
    title: "ページが見つかりません",
  },
  notfoundOwnerSwitch:
    "ほかの持ち主のものなら、メニューの「持ち主」を切り替えると見られることがあります。",
} as const;

/** 状態ごとの本文に、相談先や持ち主の切り替えの案内を足す。 */
const bodyText = (props: ErrorPagePresentationalProps): string => {
  const { body } = text[props.kind];
  if (props.kind === "forbidden" && props.contact !== "none") {
    return `${body}${text.forbiddenContact[props.contact]}`;
  }
  if (props.kind === "notfound" && props.ownerSwitch === "available") {
    return `${body}${text.notfoundOwnerSwitch}`;
  }
  return body;
};

interface BackLink {
  readonly target: ErrorPageBackTarget;
  readonly to: string;
}

/** 403 はホームへ、404 はコンテナが決めた戻り先へ戻す。 */
const backLink = (props: ErrorPagePresentationalProps): BackLink => {
  if (props.kind === "forbidden") {
    return { target: "home", to: props.homeTo };
  }
  return props.back;
};

/**
 * 403 で案内する相談先。コンテナが Problem の `code` から決める。
 * `auth.owner_required` は貸し手、`organization.admin_required` は組織の管理者。
 * 貸し手自身が見る場合や、相談しても解決しない拒否（`request.cross_origin` など）は `none`。
 */
export type ErrorPageForbiddenContact = "lender" | "orgAdmin" | "none";

/** 404 の戻り先の画面。戻る文字リンクには行き先の画面名を書く（ui-guidelines.md）。 */
export type ErrorPageBackTarget = keyof typeof text.back;

/**
 * screens.md の「エラー画面」の `kind`。戻り先はコンテナが決めて渡す。
 * 401 はこの画面を出さず、ログイン画面へ移す。
 */
export type ErrorPagePresentationalProps =
  | {
      readonly kind: "forbidden";
      readonly homeTo: string;
      readonly contact: ErrorPageForbiddenContact;
    }
  | {
      readonly kind: "notfound";
      /** 対象の一覧があればその一覧、なければホーム。 */
      readonly back: BackLink;
      /** 持ち主を切り替えられる場合だけ案内を出す。 */
      readonly ownerSwitch: "available" | "none";
    };

/**
 * API の 403・404 を受けて出すエラー画面。
 * 予期しない例外の受け皿（RouteErrorPresentational）とは別の画面。
 */
export const ErrorPagePresentational = (props: ErrorPagePresentationalProps): ReactElement => {
  const { title } = text[props.kind];
  const back = backLink(props);
  return (
    <main className="ps-standalone">
      <PageHeader title={title} />
      <Stack>
        <Text>{bodyText(props)}</Text>
        <ButtonLink to={back.to} variant="text">
          {text.back[back.target]}
        </ButtonLink>
      </Stack>
    </main>
  );
};
