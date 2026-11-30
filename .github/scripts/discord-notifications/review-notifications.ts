// プルリクのレビューを、差分へのコメントも含めて1件の通知にまとめる。
// GitHub は差分へのコメントをレビューの送信と同時に1件ずつ送るため、コメントごとには通知しない。
import { DISCORD_CONTENT_LIMIT } from "./discord-webhook.ts";
import type { Mentions } from "./mentions.ts";
import { isClaude, loginOf, UNKNOWN_LOGIN } from "./mentions.ts";
import { commentMessage, quotedPreview, truncate } from "./messages.ts";
import type {
  Notifier,
  PullRequestsApi,
  Repository,
  ReviewSubmittedPayload,
} from "./notification-event.ts";

type Review = ReviewSubmittedPayload["review"];
type ReviewComment = Awaited<ReturnType<PullRequestsApi["listCommentsForReview"]>>["data"][number];

interface ReviewMessage {
  readonly mentioned: readonly string[];
  readonly message: string;
}

const REVIEW_SNIPPET_LIMIT = 200;
/** 1つのレビューから取得する差分へのコメントの上限。REST API の1ページの上限に合わせる。 */
const REVIEW_COMMENTS_FETCHED = 100;
/** 通知に抜粋を載せるコメントの数と、1件あたりの抜粋の長さ。残りは件数だけ示す。 */
const REVIEW_COMMENTS_SHOWN = 3;
const REVIEW_COMMENT_SNIPPET_LIMIT = 150;

/** 通知に抜粋を載せる差分へのコメント。レビュー単位とプルリク単位の API のどちらの結果も渡せる。 */
export type DiffComment = Pick<ReviewComment, "body" | "html_url" | "path">;

export const hasText = (line: string): boolean => line !== "";

export const reviewSnippet = (body: string): string => {
  if (body === "") {
    return "";
  }
  return `\n> ${truncate(body, REVIEW_SNIPPET_LIMIT).replaceAll("\n", "\n> ")}`;
};

/** レビューと同時に送られた差分へのコメント。 */
export const reviewCommentsOf = async (
  { pull_request: pullRequest, review }: ReviewSubmittedPayload,
  pulls: PullRequestsApi,
  { owner, repo }: Repository,
): Promise<ReviewComment[]> => {
  const { data } = await pulls.listCommentsForReview({
    owner,
    // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
    per_page: REVIEW_COMMENTS_FETCHED,
    // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
    pull_number: pullRequest.number,
    repo,
    // biome-ignore lint/style/useNamingConvention: GitHub の REST API が定める引数名。
    review_id: review.id,
  });
  return data;
};

/**
 * コメント1件のファイルと抜粋。レビュー単位の API は行番号を返さないため、ファイルだけを示す。
 * プルリクの埋め込みが重ならないよう、リンクは展開させない。
 */
export const commentEntry = (comment: DiffComment): string =>
  [
    `・[\`${comment.path}\`](<${comment.html_url}>)`,
    quotedPreview(comment.body, REVIEW_COMMENT_SNIPPET_LIMIT),
  ]
    .filter(hasText)
    .join("\n");

export const remainingLine = (remaining: number): string => {
  if (remaining === 0) {
    return "";
  }
  return `ほか${remaining}件`;
};

/** 先頭 shown 件のコメントの抜粋と、残りの件数。 */
export const commentLines = (comments: readonly DiffComment[], shown: number): string[] => {
  if (comments.length === 0) {
    return [];
  }
  return [
    `📝 差分へのコメント ${comments.length}件`,
    ...comments.slice(0, shown).map(commentEntry),
    remainingLine(comments.length - shown),
  ];
};

/** head と tail の間に、先頭 shown 件のコメントの抜粋を挟んだ通知文。 */
export const withCommentLines = (
  head: readonly string[],
  comments: readonly DiffComment[],
  tail: readonly string[],
  shown: number,
): string => [...head, ...commentLines(comments, shown), ...tail].filter(hasText).join("\n");

/** Discord の文字数の上限に収まるまで、抜粋するコメントを減らす。 */
export const fitCommentLines = (
  head: readonly string[],
  comments: readonly DiffComment[],
  tail: readonly string[],
): string => {
  for (let shown = Math.min(REVIEW_COMMENTS_SHOWN, comments.length); shown > 0; shown -= 1) {
    const message = withCommentLines(head, comments, tail, shown);
    if (message.length <= DISCORD_CONTENT_LIMIT) {
      return message;
    }
  }
  return withCommentLines(head, comments, tail, 0);
};

/** 本文がなくコメントが1件だけのレビュー。スレッドへの返信や単独のコメントがこれに当たる。 */
export const singleCommentOf = (
  { state }: Review,
  body: string,
  comments: readonly ReviewComment[],
): ReviewComment | undefined => {
  if (body !== "" || state.toLowerCase() !== "commented" || comments.length !== 1) {
    return undefined;
  }
  return comments[0];
};

export const isOwnReview = (author: string, reviewer: string): boolean =>
  author !== UNKNOWN_LOGIN && author === reviewer;

/** 通知の1行目の主語。自分のプルリクへのレビューでは作成者を呼ばない。 */
export const actorOf = (author: string, reviewer: string, mentions: Mentions): string => {
  if (isOwnReview(author, reviewer)) {
    return reviewer;
  }
  return `${mentions.of(author)} ${reviewer}`;
};

/** コメント1件だけなら従来のコメント通知と同じ形に、それ以外はレビューの要約にする。 */
export const reviewMessage = (
  { pull_request: pullRequest, review }: ReviewSubmittedPayload,
  actor: string,
  comments: readonly ReviewComment[],
  mentions: Mentions,
): ReviewMessage => {
  const body = (review.body ?? "").trim();
  const single = singleCommentOf(review, body, comments);
  if (single !== undefined) {
    return commentMessage(
      {
        body: single.body,
        heading: `💬 ${actor}がプルリクの差分にコメントしました`,
        title: pullRequest.title,
        url: single.html_url,
      },
      mentions,
    );
  }
  const mentioned = mentions.inBody(
    [body, ...comments.map((comment): string => comment.body)].join("\n"),
  );
  const message = fitCommentLines(
    [
      `💬 ${actor}がプルリクをレビューしました！ (${review.state.toUpperCase()})`,
      `[**${pullRequest.title}**](${pullRequest.html_url}#pullrequestreview-${review.id})`,
      reviewSnippet(body),
    ],
    comments,
    [mentions.line(mentioned)],
  );
  return { mentioned, message };
};

/**
 * 自分のプルリクへのレビューは、スレッドへの返信などコメントがあるときだけ通知する。
 * Claude は差分へのコメントを1件ずつ付けるため、ここでは通知せず、
 * レビューの実行が終わったときにまとめて通知する（claude-review-notifications.ts）。
 */
export const notifyReviewSubmitted = async (
  payload: ReviewSubmittedPayload,
  pulls: PullRequestsApi,
  repository: Repository,
  { mentions, webhook }: Notifier,
): Promise<void> => {
  const author = loginOf(payload.pull_request.user);
  const reviewer = loginOf(payload.review.user);
  if (isClaude(reviewer)) {
    return;
  }
  const comments = await reviewCommentsOf(payload, pulls, repository);
  if (isOwnReview(author, reviewer) && comments.length === 0) {
    return;
  }
  const actor = actorOf(author, reviewer, mentions);
  const { mentioned, message } = reviewMessage(payload, actor, comments, mentions);
  await webhook.post(message, [author, ...mentioned]);
};
