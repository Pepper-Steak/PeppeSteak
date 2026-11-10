// プルリクの作成・レビュー依頼・マージ・レビュー・差分へのコメントを通知する。
import { isCopilot, loginOf, UNKNOWN_LOGIN } from "./mentions.ts";
import { commentMessage, truncate } from "./messages.ts";
import type {
  Notifier,
  PullRequestPayload,
  ReviewCommentCreatedPayload,
  ReviewSubmittedPayload,
} from "./notification-event.ts";

type ReviewRequestedPayload = Extract<PullRequestPayload, { action: "review_requested" }>;
type ClosedPayload = Extract<PullRequestPayload, { action: "closed" }>;
type PullRequest = PullRequestPayload["pull_request"];

const REVIEW_SNIPPET_LIMIT = 200;

/** レビューを依頼された利用者。チームは login を持たないため含めない。 */
export const requestedReviewers = (pullRequest: PullRequest): string[] =>
  (pullRequest.requested_reviewers ?? []).flatMap((reviewer): string[] => {
    if (reviewer !== null && "login" in reviewer) {
      return [reviewer.login];
    }
    return [];
  });

/** 今回のイベントで依頼された利用者。チームへの依頼なら undefined。 */
export const requestedReviewerOf = (payload: ReviewRequestedPayload): string | undefined => {
  if ("requested_reviewer" in payload) {
    return payload.requested_reviewer?.login;
  }
  return undefined;
};

export const notifyReviewRequested = async (
  payload: ReviewRequestedPayload,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  const { pull_request: pullRequest } = payload;
  const reviewers = requestedReviewers(pullRequest);
  const batched = mentions.batch(
    requestedReviewerOf(payload),
    reviewers.filter((login): boolean => !isCopilot(login)),
  );
  if (batched === undefined) {
    return;
  }
  const requester = loginOf(payload.sender);
  const message = [
    `${mentions.of(requester)}が${batched}にレビューを依頼しました！`,
    `[**${pullRequest.title}**](${pullRequest.html_url})`,
  ].join("\n");
  await webhook.post(message, [requester, ...reviewers]);
};

export const notifyPullRequestOpened = async (
  pullRequest: PullRequest,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  const reviewers = requestedReviewers(pullRequest).filter((login): boolean => !isCopilot(login));
  const batched = mentions.batch(reviewers[0], reviewers);
  if (batched === undefined) {
    return;
  }
  const author = loginOf(pullRequest.user);
  const message = [
    `🆕 ${mentions.of(author)}がプルリクを作成しました！ ${batched}`,
    `[**${pullRequest.title}**](${pullRequest.html_url})`,
  ].join("\n");
  await webhook.post(message, [author, ...reviewers]);
};

export const notifyPullRequestMerged = async (
  { pull_request: pullRequest, sender }: ClosedPayload,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  if (pullRequest.merged !== true) {
    return;
  }
  const merger = pullRequest.merged_by?.login ?? loginOf(sender);
  const author = loginOf(pullRequest.user);
  const message = [
    `✅ ${mentions.of(merger)}が${mentions.of(author)}のプルリクをマージしました！`,
    `[**${pullRequest.title}**](${pullRequest.html_url})`,
  ].join("\n");
  await webhook.post(message, [merger, author]);
};

export const notifyPullRequest = async (
  payload: PullRequestPayload,
  notifier: Notifier,
): Promise<void> => {
  switch (payload.action) {
    case "review_requested":
      await notifyReviewRequested(payload, notifier);
      break;
    case "opened":
    case "ready_for_review":
    case "reopened":
      await notifyPullRequestOpened(payload.pull_request, notifier);
      break;
    case "closed":
      await notifyPullRequestMerged(payload, notifier);
      break;
    default:
      break;
  }
};

export const reviewSnippet = (body: string): string => {
  if (body === "") {
    return "";
  }
  return `\n> ${truncate(body, REVIEW_SNIPPET_LIMIT).replaceAll("\n", "\n> ")}`;
};

/** 自分のプルリクへのレビューは通知しない。 */
export const notifyReviewSubmitted = async (
  { pull_request: pullRequest, review }: ReviewSubmittedPayload,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  const reviewer = loginOf(review.user);
  const author = loginOf(pullRequest.user);
  if (author !== UNKNOWN_LOGIN && author === reviewer) {
    return;
  }
  const body = (review.body ?? "").trim();
  const mentioned = mentions.inBody(body);
  const message = [
    `💬 ${mentions.of(author)} ${reviewer}がプルリクをレビューしました！ (${review.state.toUpperCase()})`,
    `[**${pullRequest.title}**](${pullRequest.html_url}#pullrequestreview-${review.id})`,
    reviewSnippet(body),
    mentions.line(mentioned),
  ]
    .filter((line): boolean => line !== "")
    .join("\n");
  await webhook.post(message, [author, ...mentioned]);
};

export const notifyReviewComment = async (
  { comment, pull_request: pullRequest }: ReviewCommentCreatedPayload,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  const { mentioned, message } = commentMessage(
    {
      body: comment.body,
      heading: `💬 ${loginOf(comment.user)}がプルリクの差分にコメントしました`,
      title: pullRequest.title,
      url: comment.html_url,
    },
    mentions,
  );
  await webhook.post(message, mentioned);
};
