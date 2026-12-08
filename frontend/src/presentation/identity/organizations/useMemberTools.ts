import { useState } from "react";
import { invitationUrl } from "./organizationLabels.ts";
import type { GitHubTool, InviteTool, IssuedLink } from "./organizationTypes.ts";
import {
  useAddGitHubMember,
  useIssueInvitation,
  useLookupGitHubUser,
} from "./useOrganizationQueries.ts";

const nameRequired = "招待する人の名前を入力してください。";
const usernameRequired = "GitHub のユーザー名を入力してください。";

const firstError = (
  ...errors: readonly (Error | null | string | false | undefined)[]
): string | undefined => {
  for (const error of errors) {
    if (typeof error === "string") {
      return error;
    }
    if (error instanceof Error) {
      return error.message;
    }
  }
  return undefined;
};

/** 招待リンクの発行。リンクは発行時に一度だけ返るので、画面のメモリにだけ置く。 */
const useInviteTool = (organizationId: string, origin: string): InviteTool => {
  const issue = useIssueInvitation(organizationId);
  const [displayName, setDisplayName] = useState<string>("");
  const [missingName, setMissingName] = useState<boolean>(false);
  let issued: IssuedLink | undefined;
  if (issue.data !== undefined) {
    issued = {
      displayName: issue.data.displayName,
      expiresAt: new Date(issue.data.expiresAt),
      url: invitationUrl(origin, issue.data.token),
    };
  }
  const onIssue = (): void => {
    setMissingName(displayName.trim() === "");
    if (displayName.trim() !== "") {
      issue.mutate(displayName, { onSuccess: () => setDisplayName("") });
    }
  };
  return {
    displayName,
    error: firstError(missingName && nameRequired, issue.error),
    issued,
    issuing: issue.isPending,
    onDisplayNameChange: setDisplayName,
    onIssue,
  };
};

/** GitHub のユーザー名で相手を確かめてから、数値の ID で加える（D-58）。 */
const useGitHubTool = (organizationId: string): GitHubTool => {
  const lookup = useLookupGitHubUser(organizationId);
  const add = useAddGitHubMember(organizationId);
  const [username, setUsername] = useState<string>("");
  const [missingName, setMissingName] = useState<boolean>(false);
  const onUsernameChange = (value: string): void => {
    setUsername(value);
    lookup.reset();
    add.reset();
  };
  const onLookup = (): void => {
    setMissingName(username.trim() === "");
    add.reset();
    if (username.trim() !== "") {
      lookup.mutate(username);
    }
  };
  const onAdd = (): void => {
    if (lookup.data !== undefined) {
      add.mutate(lookup.data.id, { onSuccess: () => lookup.reset() });
    }
  };
  return {
    added: add.data?.displayName,
    adding: add.isPending,
    error: firstError(missingName && usernameRequired, lookup.error, add.error),
    found: lookup.data,
    looking: lookup.isPending,
    onAdd,
    onLookup,
    onUsernameChange,
    username,
  };
};

export { useGitHubTool, useInviteTool };
