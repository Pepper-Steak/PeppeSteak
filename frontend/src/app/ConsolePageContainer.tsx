import type { ReactElement } from "react";
import { Card } from "../components/ui/Card/Card.tsx";
import { Text } from "../components/ui/Text/Text.tsx";
import { ConsolePagePresentational } from "../shell/ConsolePagePresentational.tsx";
import { useConsoleScope } from "../shell/layouts/consoleScope.ts";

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
