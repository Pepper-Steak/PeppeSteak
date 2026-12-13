import { createBrowserRouter, type DataRouter, type RouteObject } from "react-router";
import { InstanceCreateContainer } from "../features/compute/create/InstanceCreateContainer.tsx";
import { InstanceDetailContainer } from "../features/compute/detail/InstanceDetailContainer.tsx";
import { HostsContainer } from "../features/compute/hosts/HostsContainer.tsx";
import { InstanceListContainer } from "../features/compute/instances/InstanceListContainer.tsx";
import { IntroductionContainer } from "../features/identity/introduction/IntroductionContainer.tsx";
import { LenderOrganizationsContainer } from "../features/identity/lenderOrganizations/LenderOrganizationsContainer.tsx";
import { OrganizationContainer } from "../features/identity/organizations/OrganizationContainer.tsx";
import type { ConsoleRole } from "../features/identity/session.ts";
import { SshKeysContainer } from "../features/identity/sshKeys/SshKeysContainer.tsx";
import { LenderActionsContainer } from "../features/lending/actions/LenderActionsContainer.tsx";
import {
  BorrowerGuideContainer,
  LenderGuideContainer,
} from "../features/lending/guide/guideContainers.tsx";
import { BorrowerHomeContainer } from "../features/lending/home/BorrowerHomeContainer.tsx";
import { LenderBorrowersContainer } from "../features/lending/lenderBorrowers/LenderBorrowersContainer.tsx";
import { LendingEndContainer } from "../features/lending/lendingEnd/LendingEndContainer.tsx";
import { OperationHistoryContainer } from "../features/lending/operationHistory/OperationHistoryContainer.tsx";
import { OperationListContainer } from "../features/lending/operations/OperationListContainer.tsx";
import { LenderHomeContainer } from "../features/lending/overview/LenderHomeContainer.tsx";
import { BorrowerStartContainer } from "../features/lending/start/BorrowerStartContainer.tsx";
import { PublicationsContainer } from "../features/publication/services/PublicationsContainer.tsx";
import { ConsoleEntryContainer } from "./ConsoleEntryContainer.tsx";
import { ConsolePageContainer } from "./ConsolePageContainer.tsx";
import { ConsoleErrorContainer } from "./errors/ConsoleErrorContainer.tsx";
import { RouteErrorContainer } from "./errors/RouteErrorContainer.tsx";
import { BorrowerOwnerLayout } from "./layouts/BorrowerOwnerLayout.tsx";
import { ConsoleLayoutContainer } from "./layouts/ConsoleLayoutContainer.tsx";
import { menuPages, roleHome } from "./layouts/consoleMenu.ts";

const trailingSlash = /\/$/u;

const homeElements: Readonly<Record<ConsoleRole, RouteObject["element"]>> = {
  borrower: <BorrowerHomeContainer />,
  owner: <LenderHomeContainer />,
};

// TODO(#96): 公開 URL の実行時設定を接続する。
// TODO(#113): 個人の借り手登録画面をルートと招待・貸出 API に接続する。
// 利用者別の下書き保存先を使う。送信中・結果確認中は移動確認を無効にし、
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
  if (role === "borrower") {
    const ownedPaths = new Set(["vms", "publications", "operations"]);
    return {
      children: [
        ...pages.filter(({ path }) => !ownedPaths.has(path)),
        {
          children: [
            { element: homeElements.borrower, index: true },
            ...pages.filter(({ path }) => ownedPaths.has(path)),
            { element: <BorrowerStartContainer />, path: "start" },
            { element: <InstanceCreateContainer />, path: "vms/create" },
            { element: <InstanceDetailContainer />, path: "vms/:instanceId" },
          ],
          element: <BorrowerOwnerLayout />,
        },
      ],
      element: <ConsoleLayoutContainer role={role} />,
      path: roleHome[role],
    };
  }
  return {
    children: [
      { element: homeElements.owner, index: true },
      ...pages,
      { element: <LenderActionsContainer />, path: "actions" },
      { element: <LendingEndContainer />, path: "borrowers/:lendingId/end" },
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
        const catalog = await import("./catalog/UiCatalog.tsx");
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
