// Issue のアサインと、Issue・プルリクへのコメントを通知する。
import type { getOctokit } from "@actions/github";
import { loginOf } from "./mentions.ts";
import { commentMessage } from "./messages.ts";
import type { IssueCommentCreatedPayload, IssuesPayload, Notifier } from "./notification-event.ts";

type CommentedIssue = IssueCommentCreatedPayload["issue"];

/** プルリクの取得に使う GitHub の REST API。 */
export type PullRequestsApi = Pick<ReturnType<typeof getOctokit>["rest"]["pulls"], "get">;

export interface Repository {
  readonly owner: string;
  readonly repo: string;
}

export const notifyIssueAssigned = async (
  payload: IssuesPayload,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  if (payload.action !== "assigned") {
    return;
  }
  const { issue } = payload;
  const assignees = issue.assignees.map(loginOf);
  const batched = mentions.batch(payload.assignee?.login, assignees);
  if (batched === undefined) {
    return;
  }
  const assigner = loginOf(payload.sender);
  const message = [
    `📌 ${mentions.of(assigner)}が${batched}にIssueをアサインしました！`,
    `[**${issue.title}**](${issue.html_url})`,
  ].join("\n");
  await webhook.post(message, [assigner, ...assignees]);
};

/** fork のプルリクには secret を渡さない方針に合わせ、コメントも通知しない。 */
export const isForkPullRequest = async (
  issue: CommentedIssue,
  pulls: PullRequestsApi,
  { owner, repo }: Repository,
): Promise<boolean> => {
  if (issue.pull_request === undefined) {
    return false;
  }
  // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
  const { data } = await pulls.get({ owner, pull_number: issue.number, repo });
  return data.head.repo?.fork === true;
};

export const subjectOf = (issue: CommentedIssue): string => {
  if (issue.pull_request === undefined) {
    return "Issue";
  }
  return "プルリク";
};

export const notifyIssueComment = async (
  { comment, issue }: IssueCommentCreatedPayload,
  pulls: PullRequestsApi,
  repository: Repository,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  if (await isForkPullRequest(issue, pulls, repository)) {
    return;
  }
  const { mentioned, message } = commentMessage(
    {
      body: comment.body,
      heading: `💬 ${loginOf(comment.user)}が${subjectOf(issue)}にコメントしました`,
      title: issue.title,
      url: comment.html_url,
    },
    mentions,
  );
  await webhook.post(message, mentioned);
};
