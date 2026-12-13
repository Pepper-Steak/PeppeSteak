import type { ReactElement } from "react";
import { Button, ButtonLink } from "../../components/ui/Button/Button.tsx";
import { Notice } from "../../components/ui/Notice/Notice.tsx";
import { PageHeader } from "../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../components/ui/Stack/Stack.tsx";
import { Text } from "../../components/ui/Text/Text.tsx";
import "../../shell/app.css";

const text = {
  body: "再読み込みしても直らないときは、ホームから開き直してください。",
  home: "ホームへ戻る",
  reload: "再読み込み",
  title: "画面を表示できませんでした",
  what: "予期しない問題が起きました",
} as const;

const errorTitle = (status: number | undefined): string => {
  if (status === undefined) {
    return text.what;
  }
  return `画面の読み込みが失敗しました（HTTP ${String(status)}）`;
};

const Detail = ({ detail }: { readonly detail: string | undefined }): ReactElement | undefined => {
  if (detail === undefined) {
    return undefined;
  }
  return <Text variant="code">{detail}</Text>;
};

export interface RouteErrorPresentationalProps {
  /** 原因の説明。開発サーバーでだけコンテナが渡す。本番では利用者に内部の情報を見せない。 */
  readonly detail?: string | undefined;
  readonly status?: number | undefined;
  readonly onReload: () => void;
}

/**
 * 画面の描画や読み込みで、予期しない例外が起きたときの表示。
 * 401・403・404 の「エラー画面」（screens.md）は API の土台で別に作る。
 */
export const RouteErrorPresentational = ({
  detail,
  onReload,
  status,
}: RouteErrorPresentationalProps): ReactElement => (
  <main className="ps-standalone">
    <PageHeader title={text.title} />
    <Stack>
      <Notice
        actions={
          <Button onClick={onReload} variant="on-tint">
            {text.reload}
          </Button>
        }
        title={errorTitle(status)}
        tone="error"
      >
        {text.body}
      </Notice>
      <ButtonLink to="/" variant="text">
        {text.home}
      </ButtonLink>
      <Detail detail={detail} />
    </Stack>
  </main>
);
