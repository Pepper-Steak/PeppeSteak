import type { ReactElement } from "react";
import { ButtonLink } from "../ui/Button/Button.tsx";
import { Card, Section } from "../ui/Card/Card.tsx";
import { Text } from "../ui/Text/Text.tsx";
import { ConsolePagePresentational } from "./ConsolePagePresentational.tsx";

const lenderActionsLabel = "要対応を見る";
const lenderOverview = "貸出の状態と、対応が必要な処理を確認できます。";

export const LenderHomeContainer = (): ReactElement => (
  <ConsolePagePresentational title="貸し手のホーム">
    <Section title="要対応">
      <Card>
        <Text>{lenderOverview}</Text>
        <ButtonLink to="/lender/actions">{lenderActionsLabel}</ButtonLink>
      </Card>
    </Section>
  </ConsolePagePresentational>
);
