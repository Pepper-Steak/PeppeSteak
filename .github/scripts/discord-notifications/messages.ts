// 通知に載せる本文の抜粋。
import type { Mentions } from "./mentions.ts";

const COMMENT_PREVIEW_LIMIT = 800;

interface CommentNotice {
  readonly body: string;
  /** 通知の1行目。 */
  readonly heading: string;
  readonly title: string;
  readonly url: string;
}

/** limit 文字を超える分を省き、省いたことを示す。 */
export const truncate = (text: string, limit: number): string => {
  if (text.length <= limit) {
    return text;
  }
  return `${text.slice(0, limit)}…`;
};

/** 本文の先頭 limit 文字を Discord の引用にする。本文が空なら空文字。 */
export const quotedPreview = (body: string, limit = COMMENT_PREVIEW_LIMIT): string => {
  const trimmed = body.trim();
  if (trimmed === "") {
    return "";
  }
  return truncate(trimmed, limit)
    .split("\n")
    .map((line): string => `> ${line}`)
    .join("\n");
};

/** コメントの通知文と、本文で言及された利用者。 */
export const commentMessage = (
  { body, heading, title, url }: CommentNotice,
  mentions: Mentions,
): { readonly mentioned: string[]; readonly message: string } => {
  const mentioned = mentions.inBody(body);
  const message = [heading, `[**${title}**](${url})`, quotedPreview(body), mentions.line(mentioned)]
    .filter((line): boolean => line !== "")
    .join("\n");
  return { mentioned, message };
};
