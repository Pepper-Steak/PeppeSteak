import {
  BookOpen,
  Building2,
  ClipboardList,
  Globe,
  House,
  KeyRound,
  type LucideIcon,
  Monitor,
  Server,
  Users,
} from "lucide-react";
import type { NavItem } from "../../components/ui/AppShell/NavRail.tsx";
import type { ConsoleRole } from "../../features/identity/session.ts";

interface MenuPage {
  readonly path: string;
  readonly label: string;
  readonly icon: LucideIcon;
}

const borrowerPages: readonly MenuPage[] = [
  { icon: Monitor, label: "VM", path: "vms" },
  { icon: Globe, label: "Web で公開", path: "publications" },
  { icon: KeyRound, label: "接続の鍵", path: "keys" },
  { icon: ClipboardList, label: "操作履歴", path: "operations" },
  { icon: Building2, label: "組織", path: "organizations" },
  { icon: BookOpen, label: "利用案内", path: "guide" },
];

const lenderPages: readonly MenuPage[] = [
  { icon: Users, label: "借り手", path: "borrowers" },
  { icon: Building2, label: "組織", path: "organizations" },
  { icon: Server, label: "提供ホスト", path: "hosts" },
  { icon: ClipboardList, label: "処理履歴", path: "operations" },
  { icon: BookOpen, label: "利用案内", path: "guide" },
];

export const roleHome: Readonly<Record<ConsoleRole, "/borrower" | "/lender">> = {
  borrower: "/borrower",
  owner: "/lender",
};

export const menuPages: Readonly<Record<ConsoleRole, readonly MenuPage[]>> = {
  borrower: borrowerPages,
  owner: lenderPages,
};

export const consoleNav = (role: ConsoleRole, count: number | undefined): readonly NavItem[] => {
  let navCount: NavItem["count"];
  if (role === "owner" && count !== undefined) {
    navCount = { label: "要対応", value: count };
  }
  const home = roleHome[role];
  return [
    { count: navCount, end: true, icon: House, label: "ホーム", to: home },
    ...menuPages[role].map(({ icon, label, path }) => ({ icon, label, to: `${home}/${path}` })),
  ];
};
