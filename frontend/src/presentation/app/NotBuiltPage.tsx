import type { ReactElement } from "react";
import { Card } from "../ui/Card/Card.tsx";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Text } from "../ui/Text/Text.tsx";
import "./app.css";

const body = "画面は docs/architecture/screens.md の順に作っていきます。";

/** まだ作っていない画面。画面ができたら routes.tsx から外す。 */
export const NotBuiltPage = (): ReactElement => (
  <main className="ps-standalone">
    <PageHeader title="この画面はまだありません" />
    <Card>
      <Text variant="muted">{body}</Text>
    </Card>
  </main>
);
