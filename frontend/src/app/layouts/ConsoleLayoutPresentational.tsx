import type { ReactElement, ReactNode } from "react";
import { AppShell } from "../../components/ui/AppShell/AppShell.tsx";
import {
  type NavItem,
  type NavOwnerSwitch,
  NavRail,
} from "../../components/ui/AppShell/NavRail.tsx";
import { Button } from "../../components/ui/Button/Button.tsx";

const logoutLabel = "ログアウト";

interface Props {
  readonly items: readonly NavItem[];
  readonly menuLabel: string;
  readonly owner?: NavOwnerSwitch | undefined;
  readonly userName: string;
  readonly onLogout: () => void;
  readonly loggingOut?: boolean | undefined;
  readonly children: ReactNode;
}

export const ConsoleLayoutPresentational = ({
  children,
  items,
  menuLabel,
  owner,
  userName,
  onLogout,
  loggingOut,
}: Props): ReactElement => (
  <AppShell
    nav={
      <NavRail
        brand="PeppeSteak"
        footer={
          <Button busy={loggingOut} onClick={onLogout} size="compact" variant="secondary">
            {logoutLabel}
          </Button>
        }
        footerInfo={userName}
        items={items}
        label={menuLabel}
        owner={owner}
      />
    }
  >
    {children}
  </AppShell>
);
