import { createBrowserRouter, type DataRouter, type RouteObject } from "react-router";
import type { ConsoleRole } from "../../application/identity/session.ts";
import { InstanceCreateContainer } from "../compute/create/InstanceCreateContainer.tsx";
import { InstanceDetailContainer } from "../compute/detail/InstanceDetailContainer.tsx";
import { HostsContainer } from "../compute/hosts/HostsContainer.tsx";
import { InstanceListContainer } from "../compute/instances/InstanceListContainer.tsx";
import { IntroductionContainer } from "../identity/introduction/IntroductionContainer.tsx";
import { LenderOrganizationsContainer } from "../identity/lenderOrganizations/LenderOrganizationsContainer.tsx";
import { OrganizationContainer } from "../identity/organizations/OrganizationContainer.tsx";
import { SshKeysContainer } from "../identity/sshKeys/SshKeysContainer.tsx";
import { BorrowerHomeContainer } from "../lending/home/BorrowerHomeContainer.tsx";
import { LenderBorrowersContainer } from "../lending/lenderBorrowers/LenderBorrowersContainer.tsx";
import { LendingEndContainer } from "../lending/lendingEnd/LendingEndContainer.tsx";
import { OperationHistoryContainer } from "../lending/operationHistory/OperationHistoryContainer.tsx";
import { OperationListContainer } from "../lending/operations/OperationListContainer.tsx";
import { LenderActionsContainer } from "../lending/overview/LenderActionsContainer.tsx";
import { LenderHomeContainer } from "../lending/overview/LenderHomeContainer.tsx";
import { BorrowerStartContainer } from "../lending/start/BorrowerStartContainer.tsx";
import { PublicationsContainer } from "../publication/PublicationsContainer.tsx";
import { ConsoleEntryContainer } from "./ConsoleEntryContainer.tsx";
import { ConsoleErrorContainer } from "./ConsoleErrorContainer.tsx";
import { ConsoleLayoutContainer } from "./ConsoleLayoutContainer.tsx";
import { ConsolePageContainer } from "./ConsolePageContainer.tsx";
import { menuPages, roleHome } from "./consoleMenu.ts";
import { BorrowerGuideContainer, LenderGuideContainer } from "./guideContainers.tsx";
import { RouteErrorContainer } from "./RouteErrorContainer.tsx";

const trailingSlash = /\/$/u;

const homeElements: Readonly<Record<ConsoleRole, RouteObject["element"]>> = {
  borrower: <BorrowerHomeContainer />,
  owner: <LenderHomeContainer />,
};

// TODO(#96): 公開 URL の実行時設定を接続する。
// TODO(#113): 個人の借り手登録画面をルートと招待・貸出 API に接続する。
// ApiUseCases から利用者別の下書き保存先を渡す。送信中・結果確認中は移動確認を無効にし、
// 貸出作成まで成功したときにだけ下書きを消す（明示的な破棄・消去を除く）。
// TODO(#100): 招待受け入れ画面をルートと acceptInvitation に接続する。
const pageElements: Readonly<
  Record<ConsoleRole, Readonly<Record<string, RouteObject["element"]>>>
> = {
  borrower: {
    guide: <BorrowerGuideContainer />,
    keys: <SshKeysContainer />,
    operations: <OperationListContainer />,
    organizations: <OrganizationContainer />,
    publications: <PublicationsContainer />,
    vms: <InstanceListContainer />,
  },
  owner: {
    borrowers: <LenderBorrowersContainer />,
    guide: <LenderGuideContainer />,
    hosts: <HostsContainer />,
    operations: <OperationHistoryContainer />,
    organizations: <LenderOrganizationsContainer />,
  },
};

const pageElement = (role: ConsoleRole, path: string, label: string): RouteObject["element"] =>
  pageElements[role][path] ?? <ConsolePageContainer title={label} />;

const roleRoute = (role: ConsoleRole): RouteObject => {
  const pages = menuPages[role].map(({ label, path }) => ({
    element: pageElement(role, path, label),
    path,
  }));
  const roleSpecificPages: RouteObject[] = [];
  if (role === "owner") {
    pages.push({ element: <LenderActionsContainer />, path: "actions" });
    pages.push({ element: <LendingEndContainer />, path: "borrowers/:lendingId/end" });
  }
  if (role === "borrower") {
    roleSpecificPages.push(
      { element: <BorrowerStartContainer />, path: "start" },
      { element: <InstanceCreateContainer />, path: "vms/create" },
      { element: <InstanceDetailContainer />, path: "vms/:instanceId" },
    );
  }
  return {
    children: [
      {
        element: homeElements[role],
        index: true,
      },
      ...pages,
      ...roleSpecificPages,
    ],
    element: <ConsoleLayoutContainer role={role} />,
    path: roleHome[role],
  };
};

const productRoutes = (): RouteObject[] => [
  { element: <ConsoleEntryContainer />, index: true },
  { element: <IntroductionContainer />, path: "intro" },
  { element: <ConsoleEntryContainer login={true} />, path: "login" },
  { element: <ConsoleErrorContainer />, path: "error" },
  roleRoute("borrower"),
  roleRoute("owner"),
  { element: <ConsoleErrorContainer />, path: "*" },
];

/** 部品の一覧は開発サーバーでだけ出す。条件を直接書くと本番のビルドから消える。 */
const pageRoutes = (): RouteObject[] => {
  if (import.meta.env.DEV) {
    const catalogRoute: RouteObject = {
      lazy: async (): Promise<Pick<RouteObject, "Component">> => {
        const catalog = await import("../catalog/UiCatalog.tsx");
        // biome-ignore lint/style/useNamingConvention: react-router の lazy が返す決まった名前。
        return { Component: catalog.UiCatalog };
      },
      path: "_ui",
    };
    return [catalogRoute, ...productRoutes()];
  }
  return productRoutes();
};

export const appRoutes = (): RouteObject[] => [
  { children: pageRoutes(), errorElement: <RouteErrorContainer />, path: "/" },
];

export const createAppRouter = (basePath: string): DataRouter =>
  createBrowserRouter(appRoutes(), { basename: basePath.replace(trailingSlash, "") });
