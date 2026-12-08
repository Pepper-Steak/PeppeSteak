import { createBrowserRouter, type DataRouter, type RouteObject } from "react-router";
import type { ConsoleRole } from "../../application/identity/session.ts";
import { IntroductionContainer } from "../identity/introduction/IntroductionContainer.tsx";
import { SshKeysContainer } from "../identity/sshKeys/SshKeysContainer.tsx";
import { ConsoleEntryContainer } from "./ConsoleEntryContainer.tsx";
import { ConsoleErrorContainer } from "./ConsoleErrorContainer.tsx";
import { ConsoleLayoutContainer } from "./ConsoleLayoutContainer.tsx";
import { ConsolePageContainer } from "./ConsolePageContainer.tsx";
import { BorrowerHomeContainer, LenderHomeContainer } from "./consoleHomes.tsx";
import { menuPages, roleHome } from "./consoleMenu.ts";
import { BorrowerGuideContainer, LenderGuideContainer } from "./guideContainers.tsx";
import { RouteErrorContainer } from "./RouteErrorContainer.tsx";

const trailingSlash = /\/$/u;

const homeElements: Readonly<Record<ConsoleRole, RouteObject["element"]>> = {
  borrower: <BorrowerHomeContainer />,
  owner: <LenderHomeContainer />,
};

const guideElements: Readonly<Record<ConsoleRole, RouteObject["element"]>> = {
  borrower: <BorrowerGuideContainer />,
  owner: <LenderGuideContainer />,
};

const pageElement = (role: ConsoleRole, path: string, label: string): RouteObject["element"] => {
  if (role === "borrower" && path === "keys") {
    return <SshKeysContainer />;
  }
  if (path === "guide") {
    return guideElements[role];
  }
  return <ConsolePageContainer title={label} />;
};

const roleRoute = (role: ConsoleRole): RouteObject => {
  const pages = menuPages[role].map(({ label, path }) => ({
    element: pageElement(role, path, label),
    path,
  }));
  if (role === "owner") {
    pages.push({ element: <ConsolePageContainer title="要対応" />, path: "actions" });
  }
  return {
    children: [
      {
        element: homeElements[role],
        index: true,
      },
      ...pages,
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
