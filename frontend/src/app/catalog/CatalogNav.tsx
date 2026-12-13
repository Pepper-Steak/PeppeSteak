import { Globe, History, House, KeyRound, Server } from "lucide-react";
import { type ReactElement, useState } from "react";
import { NavRail } from "../../components/ui/AppShell/NavRail.tsx";
import { Button } from "../../components/ui/Button/Button.tsx";

const logoutSample = "ログアウト（見本）";

const navItems = [
  { end: true, icon: House, label: "ホーム", to: "/" },
  { icon: Server, label: "VM", to: "/vms" },
  { icon: KeyRound, label: "接続の鍵", to: "/ssh-keys" },
  { icon: Globe, label: "Web で公開", to: "/publications" },
  { count: { label: "要対応", value: 2 }, icon: History, label: "部品の一覧", to: "/_ui" },
] as const;

export const CatalogNav = ({ user }: { readonly user: string }): ReactElement => {
  const [owner, setOwner] = useState("me");
  return (
    <NavRail
      brand="PeppeSteak"
      footer={<Button variant="secondary">{logoutSample}</Button>}
      footerInfo={<span>{user}</span>}
      items={navItems}
      label="メニュー"
      owner={{
        label: "表示する持ち主",
        onChange: setOwner,
        options: [
          { label: "自分", value: "me" },
          { label: "team-a", value: "team-a" },
        ],
        value: owner,
      }}
    />
  );
};
