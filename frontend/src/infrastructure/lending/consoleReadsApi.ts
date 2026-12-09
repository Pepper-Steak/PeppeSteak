import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  ConsoleLending,
  ConsoleLendingStatus,
  ConsoleReads,
  NoConsoleLending,
} from "../../application/lending/consoleReads.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";

const notFound = 404;

export const createConsoleReads = (client: ApiClient): ConsoleReads => ({
  getActionRequiredCount: (): Promise<ApiResult<number>> =>
    sendApiRequest(
      () => client.request("get", "/admin/action-required"),
      ({ items }) => items.length,
    ),
  getLending: async (borrowerId: string): Promise<ApiResult<ConsoleLending | NoConsoleLending>> => {
    const result = await sendApiRequest(
      () =>
        client.request("get", "/borrowers/{borrowerId}/lending", {
          params: { path: { borrowerId } },
        }),
      ({ status, expiresAt, limits, usage }) => ({
        expiresAt,
        kind: "present" as const,
        limits,
        status,
        usage,
      }),
    );
    if (
      result.kind === "problem" &&
      result.status === notFound &&
      result.code === "lending.not_found"
    ) {
      return { data: { kind: "none" }, kind: "success" };
    }
    return result;
  },
  getLendingStatus: async (borrowerId: string): Promise<ApiResult<ConsoleLendingStatus>> => {
    const result = await sendApiRequest(
      () =>
        client.request("get", "/borrowers/{borrowerId}/lending", {
          params: { path: { borrowerId } },
        }),
      ({ status }) => status,
    );
    if (
      result.kind === "problem" &&
      result.status === notFound &&
      result.code === "lending.not_found"
    ) {
      return { data: "none", kind: "success" };
    }
    return result;
  },
});
