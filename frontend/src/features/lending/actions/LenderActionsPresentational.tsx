import type { ReactElement } from "react";
import { PageHeader } from "../../../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../../../components/ui/Stack/Stack.tsx";
import { Text } from "../../../components/ui/Text/Text.tsx";
import { ActionListPresentational } from "../ActionListPresentational.tsx";
import type { ActionState } from "../overviewViewModel.ts";

const guidance = "自動で直らない問題を、重要な順に表示します。解消すると一覧から消えます。";
const back = { label: "ホームへ戻る", to: "/lender" };

const LenderActionsPresentational = ({
  state,
  now,
}: {
  readonly state: ActionState;
  readonly now: Date;
}): ReactElement => (
  <Stack gap="large">
    <PageHeader back={back} title="要対応" />
    <Text>{guidance}</Text>
    <ActionListPresentational now={now} state={state} />
  </Stack>
);

export { LenderActionsPresentational };
