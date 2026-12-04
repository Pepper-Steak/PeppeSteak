// workflow の on で受け取る GitHub のイベントと、通知の処理に渡す道具。
import type { getOctokit } from "@actions/github";
import type { components } from "@octokit/openapi-webhooks-types";
import type { DiscordWebhook } from "./discord-webhook.ts";
import type { Mentions } from "./mentions.ts";

type Schemas = components["schemas"];

/** 通知に使う GitHub のプルリクの REST API。 */
export type PullRequestsApi = Pick<
  ReturnType<typeof getOctokit>["rest"]["pulls"],
  "get" | "listCommentsForReview" | "listReviewComments"
>;

export interface Repository {
  readonly owner: string;
  readonly repo: string;
}

export type IssuesPayload = Schemas["webhook-issues-opened"] | Schemas["webhook-issues-assigned"];

export type PullRequestPayload =
  | Schemas["webhook-pull-request-opened"]
  | Schemas["webhook-pull-request-ready-for-review"]
  | Schemas["webhook-pull-request-review-requested"]
  | Schemas["webhook-pull-request-reopened"]
  | Schemas["webhook-pull-request-closed"];

export type ReviewSubmittedPayload = Schemas["webhook-pull-request-review-submitted"];

export type IssueCommentCreatedPayload = Schemas["webhook-issue-comment-created"];

export type WorkflowRunCompletedPayload = Schemas["webhook-workflow-run-completed"];

/** eventName で payload の型が決まる。workflow の on と揃える。 */
export type NotificationEvent =
  | { readonly eventName: "issues"; readonly payload: IssuesPayload }
  | { readonly eventName: "pull_request"; readonly payload: PullRequestPayload }
  | { readonly eventName: "pull_request_review"; readonly payload: ReviewSubmittedPayload }
  | { readonly eventName: "issue_comment"; readonly payload: IssueCommentCreatedPayload }
  | { readonly eventName: "workflow_run"; readonly payload: WorkflowRunCompletedPayload };

export interface Notifier {
  readonly mentions: Mentions;
  readonly webhook: DiscordWebhook;
}
