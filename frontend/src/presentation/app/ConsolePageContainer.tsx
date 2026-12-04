import type { ReactElement } from "react";
import { Card } from "../ui/Card/Card.tsx";
import { Text } from "../ui/Text/Text.tsx";
import { ConsolePagePresentational } from "./ConsolePagePresentational.tsx";
import { useConsoleScope } from "./consoleScope.ts";

const comingSoon = "この機能は準備中です。";

export const ConsolePageContainer = ({ title }: { readonly title: string }): ReactElement => {
  const { ownerLabel } = useConsoleScope();
  return (
    <ConsolePagePresentational ownerLabel={ownerLabel} title={title}>
      <Card>
        <Text variant="muted">{comingSoon}</Text>
      </Card>
    </ConsolePagePresentational>
  );
};
