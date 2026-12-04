import type { ReactElement, ReactNode } from "react";
import { PageHeader } from "../ui/PageHeader/PageHeader.tsx";
import { Stack } from "../ui/Stack/Stack.tsx";

interface Props {
  readonly title: string;
  readonly techName?: string | undefined;
  readonly ownerLabel?: string | undefined;
  readonly children: ReactNode;
}

export const ConsolePagePresentational = ({
  children,
  ownerLabel,
  techName,
  title,
}: Props): ReactElement => (
  <Stack gap="large">
    <PageHeader owner={ownerLabel} techName={techName} title={title} />
    {children}
  </Stack>
);
