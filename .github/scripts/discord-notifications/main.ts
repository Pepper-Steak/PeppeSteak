// GitHub のイベントを Discord の webhook に通知する入口。
// actions/github-script が Node の型除去でこのファイルを読み込み、依存を渡して呼ぶ。
// 実行時の import はこのディレクトリの .ts だけで、依存のインストールは不要。
import { notifyClaudeReviewRun } from "./claude-review-notifications.ts";
import { DiscordWebhook } from "./discord-webhook.ts";
import { notifyIssueAssigned, notifyIssueComment } from "./issue-notifications.ts";
import { Mentions } from "./mentions.ts";
import type {
  NotificationEvent,
  Notifier,
  PullRequestsApi,
  Repository,
} from "./notification-event.ts";
import { notifyPullRequest } from "./pull-request-notifications.ts";
import { notifyReviewSubmitted } from "./review-notifications.ts";

/** github-script の引数と実行環境から、通知に使うものだけを受け取る。 */
export interface NotifierDependencies {
  readonly context: NotificationEvent & { readonly repo: Repository };
  readonly core: { readonly setFailed: (message: string) => void };
  /** GitHub の login と Discord のユーザー ID の対応。 */
  readonly discordIds: Readonly<Record<string, string>>;
  readonly fetch: typeof fetch;
  readonly github: { readonly rest: { readonly pulls: PullRequestsApi } };
  readonly webhookUrl: string | undefined;
}

export const notifyDiscord = async (dependencies: NotifierDependencies): Promise<void> => {
  const { context, github } = dependencies;
  const mentions = new Mentions(dependencies.discordIds);
  const notifier: Notifier = { mentions, webhook: new DiscordWebhook(dependencies, mentions) };

  switch (context.eventName) {
    case "issues":
      await notifyIssueAssigned(context.payload, notifier);
      break;
    case "pull_request":
      await notifyPullRequest(context.payload, notifier);
      break;
    case "pull_request_review":
      await notifyReviewSubmitted(context.payload, github.rest.pulls, context.repo, notifier);
      break;
    case "issue_comment":
      await notifyIssueComment(context.payload, github.rest.pulls, context.repo, notifier);
      break;
    case "workflow_run":
      await notifyClaudeReviewRun(context.payload, github.rest.pulls, context.repo, notifier);
      break;
    default:
      break;
  }
};
