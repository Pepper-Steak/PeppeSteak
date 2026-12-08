import { createBrowserRouter, type DataRouter, type RouteObject } from "react-router";
import type { ConsoleRole } from "../../application/identity/session.ts";
import { InstanceCreateContainer } from "../compute/create/InstanceCreateContainer.tsx";
import { InstanceDetailContainer } from "../compute/detail/InstanceDetailContainer.tsx";
import { InstanceListContainer } from "../compute/instances/InstanceListContainer.tsx";
import { LenderOrganizationsContainer } from "../identity/lenderOrganizations/LenderOrganizationsContainer.tsx";
import { OrganizationContainer } from "../identity/organizations/OrganizationContainer.tsx";
import { SshKeysContainer } from "../identity/sshKeys/SshKeysContainer.tsx";
import { BorrowerHomeContainer } from "../lending/home/BorrowerHomeContainer.tsx";
import { OperationListContainer } from "../lending/operations/OperationListContainer.tsx";
import { BorrowerStartContainer } from "../lending/start/BorrowerStartContainer.tsx";
import { ConsoleEntryContainer } from "./ConsoleEntryContainer.tsx";
import { ConsoleErrorContainer } from "./ConsoleErrorContainer.tsx";
import { ConsoleLayoutContainer } from "./ConsoleLayoutContainer.tsx";
import { ConsolePageContainer } from "./ConsolePageContainer.tsx";
import { LenderHomeContainer } from "./consoleHomes.tsx";
import { menuPages, roleHome } from "./consoleMenu.ts";
import { RouteErrorContainer } from "./RouteErrorContainer.tsx";

const trailingSlash = /\/$/u;

const homeElements: Readonly<Record<ConsoleRole, RouteObject["element"]>> = {
  borrower: <BorrowerHomeContainer />,
  owner: <LenderHomeContainer />,
};

const organizationPages: Readonly<Record<ConsoleRole, RouteObject["element"]>> = {
  borrower: <OrganizationContainer />,
  owner: <LenderOrganizationsContainer />,
};

const pageElement = (role: ConsoleRole, path: string, label: string): RouteObject["element"] => {
  if (role === "borrower" && path === "keys") {
    return <SshKeysContainer />;
  }
  if (role === "borrower" && path === "vms") {
    return <InstanceListContainer />;
  }
  if (role === "borrower" && path === "operations") {
    return <OperationListContainer />;
  }
  if (path === "organizations") {
    return organizationPages[role];
  }
  return <ConsolePageContainer title={label} />;
};

const roleRoute = (role: ConsoleRole): RouteObject => {
  const pages = menuPages[role].map(({ label, path }) => ({
    element: pageElement(role, path, label),
    path,
  }));
  const roleSpecificPages: RouteObject[] = [];
  if (role === "owner") {
    pages.push({ element: <ConsolePageContainer title="要対応" />, path: "actions" });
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
