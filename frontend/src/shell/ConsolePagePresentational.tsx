import type { ReactElement, ReactNode } from "react";
import { PageHeader } from "../components/ui/PageHeader/PageHeader.tsx";
import { Stack } from "../components/ui/Stack/Stack.tsx";

interface Props {
  readonly title: string;
  readonly techName?: string | undefined;
  readonly ownerLabel?: string | undefined;
  /** 見出しの右に置く画面の主ボタン（メニュー直下の画面だけ）。 */
  readonly actions?: ReactNode | undefined;
  readonly children: ReactNode;
}

export const ConsolePagePresentational = ({
  actions,
  children,
  ownerLabel,
  techName,
  title,
}: Props): ReactElement => (
  <Stack gap="large">
    <PageHeader actions={actions} owner={ownerLabel} techName={techName} title={title} />
    {children}
  </Stack>
);
