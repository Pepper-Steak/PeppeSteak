// Claude Code Review の実行で付いた差分へのコメントを、実行が終わったときに1件の通知にまとめる。
// Claude は差分へのコメントを1件ずつ付け、GitHub はそのたびにレビューの送信を送る。
// レビューの送信ごとには通知しない（review-notifications.ts）。
import type { Mentions } from "./mentions.ts";
import { CLAUDE_LOGIN, isClaude, loginOf } from "./mentions.ts";
import type {
  Notifier,
  PullRequestsApi,
  Repository,
  WorkflowRunCompletedPayload,
} from "./notification-event.ts";
import type { DiffComment } from "./review-notifications.ts";
import { actorOf, fitCommentLines } from "./review-notifications.ts";

type WorkflowRun = WorkflowRunCompletedPayload["workflow_run"];
type PullRequestComment = Awaited<
  ReturnType<PullRequestsApi["listReviewComments"]>
>["data"][number];
type PullRequest = Awaited<ReturnType<PullRequestsApi["get"]>>["data"];

/** 1回の実行で読む差分へのコメントの上限。REST API の1ページの上限に合わせる。 */
const COMMENTS_FETCHED = 100;

/** 実行の対象のプルリクの番号。プルリク以外から起動された実行では undefined。 */
export const pullNumberOf = (run: WorkflowRun): number | undefined => {
  const [target] = run.pull_requests;
  if (target === undefined || target === null) {
    return undefined;
  }
  return target.number;
};

/**
 * その実行で Claude が付けたコメント。
 * 同じプルリクの実行は待たされることがあり、起動の時刻だけでは前の実行のコメントも入る。
 * レビューは head のコミットにコメントを付けるので、コミットでも絞る。
 */
export const isCommentOfRun = (comment: PullRequestComment, run: WorkflowRun): boolean =>
  isClaude(loginOf(comment.user)) &&
  comment.original_commit_id === run.head_sha &&
  comment.created_at >= run.run_started_at &&
  comment.created_at <= run.updated_at;

export const commentsOfRun = async (
  run: WorkflowRun,
  pullNumber: number,
  pulls: PullRequestsApi,
  { owner, repo }: Repository,
): Promise<PullRequestComment[]> => {
  const { data } = await pulls.listReviewComments({
    direction: "asc",
    owner,
    // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
    per_page: COMMENTS_FETCHED,
    // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
    pull_number: pullNumber,
    repo,
    since: run.run_started_at,
    sort: "created",
  });
  return data.filter((comment): boolean => isCommentOfRun(comment, run));
};

/** レビューの通知と同じ形で、Claude の差分へのコメントの件数と抜粋を示す。 */
export const claudeReviewMessage = (
  pullRequest: PullRequest,
  comments: readonly DiffComment[],
  mentions: Mentions,
): string =>
  fitCommentLines(
    [
      `💬 ${actorOf(loginOf(pullRequest.user), CLAUDE_LOGIN, mentions)}がプルリクをレビューしました！`,
      `[**${pullRequest.title}**](${pullRequest.html_url})`,
    ],
    comments,
    [],
  );

/** Claude が差分へのコメントを付けなかった実行は通知しない。 */
export const notifyClaudeReviewRun = async (
  { workflow_run: run }: WorkflowRunCompletedPayload,
  pulls: PullRequestsApi,
  repository: Repository,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  const pullNumber = pullNumberOf(run);
  if (pullNumber === undefined) {
    return;
  }
  const comments = await commentsOfRun(run, pullNumber, pulls, repository);
  if (comments.length === 0) {
    return;
  }
  const { data: pullRequest } = await pulls.get({
    owner: repository.owner,
    // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
    pull_number: pullNumber,
    repo: repository.repo,
  });
  await webhook.post(claudeReviewMessage(pullRequest, comments, mentions), [
    loginOf(pullRequest.user),
  ]);
};
