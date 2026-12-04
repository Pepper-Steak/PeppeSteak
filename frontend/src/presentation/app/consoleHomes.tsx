import { useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import type { BorrowerOwner } from "../../application/identity/ownerSelection.ts";
import type { ConsoleLendingStatus } from "../../application/lending/consoleReads.ts";
import { unwrapApiResult } from "../api/apiErrors.ts";
import { ownerQueryKey } from "../query/queryKeys.ts";
import { ButtonLink } from "../ui/Button/Button.tsx";
import { Card, Section } from "../ui/Card/Card.tsx";
import { Notice } from "../ui/Notice/Notice.tsx";
import { Text } from "../ui/Text/Text.tsx";
import { ApiReadFeedback } from "./ApiReadFeedback.tsx";
import { useApiUseCases } from "./apiUseCasesContext.ts";
import { ConsolePagePresentational } from "./ConsolePagePresentational.tsx";
import { useConsoleScope } from "./consoleScope.ts";

const statusLabels: Readonly<Record<ConsoleLendingStatus, string>> = {
  active: "貸出中",
  none: "現在の貸出はありません",
  paused: "一時停止中",
  terminated: "終了済み",
  terminating: "終了処理中",
};

const BorrowerLending = ({ owner }: { readonly owner: BorrowerOwner }): ReactElement => {
  const { consoleReads } = useApiUseCases();
  const lending = useQuery({
    queryFn: async (): Promise<ConsoleLendingStatus> =>
      unwrapApiResult(await consoleReads.getLendingStatus(owner.id)),
    queryKey: ownerQueryKey("lending", owner, "current"),
  });
  if (lending.isError) {
    return (
      <ApiReadFeedback
        error={lending.error}
        onRetry={lending.refetch}
        title="貸出を取得できませんでした"
      />
    );
  }
  if (lending.data === undefined) {
    return <Notice title="貸出を確認中" tone="note" />;
  }
  return (
    <Section title="貸出の状態">
      <Card>
        <Text>{statusLabels[lending.data]}</Text>
      </Card>
    </Section>
  );
};

const lenderActionsLabel = "要対応を見る";

export const BorrowerHomeContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  let body = <Notice title="表示できる持ち主がいません" tone="note" />;
  if (owner !== undefined) {
    body = <BorrowerLending owner={owner} />;
  }
  return (
    <ConsolePagePresentational ownerLabel={ownerLabel} title="借り手のホーム">
      {body}
    </ConsolePagePresentational>
  );
};

export const LenderHomeContainer = (): ReactElement => (
  <ConsolePagePresentational title="貸し手のホーム">
    <Section title="要対応">
      <Card>
        <ButtonLink to="/lender/actions">{lenderActionsLabel}</ButtonLink>
      </Card>
    </Section>
  </ConsolePagePresentational>
);
