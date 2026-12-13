import { createBrowserRouter, type DataRouter, type RouteObject } from "react-router";
import { Notice } from "../components/ui/Notice/Notice.tsx";
import { ConsoleEntryContainer } from "./ConsoleEntryContainer.tsx";
import { ConsoleErrorContainer } from "./errors/ConsoleErrorContainer.tsx";
import { RouteErrorContainer } from "./errors/RouteErrorContainer.tsx";
import { BorrowerOwnerLayout } from "./layouts/BorrowerOwnerLayout.tsx";
import { ConsoleLayoutContainer } from "./layouts/ConsoleLayoutContainer.tsx";
import { roleHome } from "./layouts/consoleMenu.ts";

import "../shell/app.css";

const trailingSlash = /\/$/u;

const lazyScreen =
  <Key extends string>(
    load: () => Promise<Record<Key, NonNullable<RouteObject["Component"]>>>,
    name: Key,
  ): (() => Promise<Pick<RouteObject, "Component">>) =>
  async (): Promise<Pick<RouteObject, "Component">> => {
    const module = await load();
    // biome-ignore lint/style/useNamingConvention: react-router の lazy が返す決まった名前。
    return { Component: module[name] };
  };

const borrowerRoute: RouteObject = {
  children: [
    {
      path: "guide",
      lazy: lazyScreen(
        () => import("../features/lending/guide/guideContainers.tsx"),
        "BorrowerGuideContainer",
      ),
    },
    {
      path: "keys",
      lazy: lazyScreen(
        () => import("../features/identity/sshKeys/SshKeysContainer.tsx"),
        "SshKeysContainer",
      ),
    },
    {
      path: "organizations",
      lazy: lazyScreen(
        () => import("../features/identity/organizations/OrganizationContainer.tsx"),
        "OrganizationContainer",
      ),
    },
    {
      children: [
        {
          index: true,
          lazy: lazyScreen(
            () => import("../features/lending/home/BorrowerHomeContainer.tsx"),
            "BorrowerHomeContainer",
          ),
        },
        {
          path: "operations",
          lazy: lazyScreen(
            () => import("../features/lending/operations/OperationListContainer.tsx"),
            "OperationListContainer",
          ),
        },
        {
          path: "publications",
          lazy: lazyScreen(
            () => import("../features/publication/services/PublicationsContainer.tsx"),
            "PublicationsContainer",
          ),
        },
        {
          path: "start",
          lazy: lazyScreen(
            () => import("../features/lending/start/BorrowerStartContainer.tsx"),
            "BorrowerStartContainer",
          ),
        },
        {
          path: "vms",
          lazy: lazyScreen(
            () => import("../features/compute/instances/InstanceListContainer.tsx"),
            "InstanceListContainer",
          ),
        },
        {
          path: "vms/create",
          lazy: lazyScreen(
            () => import("../features/compute/create/InstanceCreateContainer.tsx"),
            "InstanceCreateContainer",
          ),
        },
        {
          path: "vms/:instanceId",
          lazy: lazyScreen(
            () => import("../features/compute/detail/InstanceDetailContainer.tsx"),
            "InstanceDetailContainer",
          ),
        },
      ],
      element: <BorrowerOwnerLayout />,
    },
  ],
  element: <ConsoleLayoutContainer consoleRole="borrower" />,
  path: roleHome.borrower,
};

const lenderRoute: RouteObject = {
  children: [
    {
      index: true,
      lazy: lazyScreen(
        () => import("../features/lending/overview/LenderHomeContainer.tsx"),
        "LenderHomeContainer",
      ),
    },
    {
      path: "actions",
      lazy: lazyScreen(
        () => import("../features/lending/actions/LenderActionsContainer.tsx"),
        "LenderActionsContainer",
      ),
    },
    {
      path: "borrowers",
      lazy: lazyScreen(
        () => import("../features/lending/lenderBorrowers/LenderBorrowersContainer.tsx"),
        "LenderBorrowersContainer",
      ),
    },
    {
      path: "borrowers/:lendingId/end",
      lazy: lazyScreen(
        () => import("../features/lending/lendingEnd/LendingEndContainer.tsx"),
        "LendingEndContainer",
      ),
    },
    {
      path: "guide",
      lazy: lazyScreen(
        () => import("../features/lending/guide/guideContainers.tsx"),
        "LenderGuideContainer",
      ),
    },
    {
      path: "hosts",
      lazy: lazyScreen(
        () => import("../features/compute/hosts/HostsContainer.tsx"),
        "HostsContainer",
      ),
    },
    {
      path: "operations",
      lazy: lazyScreen(
        () => import("../features/lending/operationHistory/OperationHistoryContainer.tsx"),
        "OperationHistoryContainer",
      ),
    },
    {
      path: "organizations",
      lazy: lazyScreen(
        () => import("../features/identity/lenderOrganizations/LenderOrganizationsContainer.tsx"),
        "LenderOrganizationsContainer",
      ),
    },
  ],
  element: <ConsoleLayoutContainer consoleRole="owner" />,
  path: roleHome.owner,
};

// TODO(#96): 公開 URL の実行時設定を接続する。
// TODO(#113): 個人の借り手登録画面をルートと招待・貸出 API に接続する。
// 利用者別の下書き保存先を使う。送信中・結果確認中は移動確認を無効にし、
// 貸出作成まで成功したときにだけ下書きを消す（明示的な破棄・消去を除く）。
// TODO(#100): 招待受け入れ画面をルートと acceptInvitation に接続する。
const productRoutes: readonly RouteObject[] = [
  { element: <ConsoleEntryContainer />, index: true },
  {
    path: "intro",
    lazy: lazyScreen(
      () => import("../features/identity/introduction/IntroductionContainer.tsx"),
      "IntroductionContainer",
    ),
  },
  { element: <ConsoleEntryContainer login={true} />, path: "login" },
  { element: <ConsoleErrorContainer />, path: "error" },
  borrowerRoute,
  lenderRoute,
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
    return [catalogRoute, ...productRoutes];
  }
  return [...productRoutes];
};

export const appRoutes = (): RouteObject[] => [
  {
    children: pageRoutes(),
    errorElement: <RouteErrorContainer />,
    hydrateFallbackElement: (
      <main className="ps-standalone">
        <Notice title="画面を読み込み中" tone="note" />
      </main>
    ),
    path: "/",
  },
];

export const createAppRouter = (basePath: string): DataRouter =>
  createBrowserRouter(appRoutes(), { basename: basePath.replace(trailingSlash, "") });
