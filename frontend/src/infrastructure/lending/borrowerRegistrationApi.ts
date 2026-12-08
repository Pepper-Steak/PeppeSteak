import type { ApiResult } from "../../application/api/ApiResult.ts";
import type {
  BorrowerRegistrationPort,
  IssuedInvitation,
  PersonalRegistrationTerms,
} from "../../application/lending/registerBorrower.ts";
import { type ApiClient, sendApiRequest } from "../api/client.ts";

const createBorrowerRegistrationApi = (client: ApiClient): BorrowerRegistrationPort => ({
  issueInvitation: (displayName: string): Promise<ApiResult<IssuedInvitation>> =>
    sendApiRequest(
      () => client.request("post", "/admin/users", { body: { displayName } }),
      ({ user, invitation }) => ({
        expiresAt: invitation.expiresAt,
        token: invitation.token,
        userId: user.id,
      }),
    ),
  createPersonalLending: (
    userId: string,
    terms: PersonalRegistrationTerms,
  ): Promise<ApiResult<string>> =>
    sendApiRequest(
      () =>
        client.request("post", "/admin/lendings", {
          body: { borrower: { id: userId, kind: "user" }, ...terms },
        }),
      ({ id }) => id,
    ),
});

export { createBorrowerRegistrationApi };
