// GitHub の login を Discord のメンションに変換する。
const COPILOT_LOGINS: ReadonlySet<string> = new Set([
  "github-copilot",
  "github-copilot[bot]",
  "copilot",
  "copilot[bot]",
]);
const LOGIN_MENTION = /(?<![a-z\d_@])@(?<login>[a-z\d](?:[a-z\d-]{0,37}[a-z\d])?)/giu;

interface Account {
  readonly login: string;
}

export const UNKNOWN_LOGIN = "(unknown)";

export const loginOf = (account: Account | null | undefined): string =>
  account?.login ?? UNKNOWN_LOGIN;

/** 同じ利用者か。login が分からない同士は同じとみなさない。 */
export const isSameUser = (login: string, other: string): boolean =>
  login !== UNKNOWN_LOGIN && login === other;

export const isCopilot = (login: string): boolean => COPILOT_LOGINS.has(login.toLowerCase());

/** Claude GitHub App として投稿したときの login。 */
export const CLAUDE_LOGIN = "claude[bot]";

export const isClaude = (login: string): boolean => login.toLowerCase() === CLAUDE_LOGIN;

/** 重複と空文字を除き、最初に現れた順を保つ。 */
export const unique = (values: readonly string[]): string[] =>
  [...new Set(values)].filter((value): boolean => value !== "");

/**
 * 最初の対象者が追加されたイベントか。
 * GitHub は対象者ごとにイベントを送るため、通知を一回にまとめるときに使う。
 */
export const isFirstAdded = (addedUser: string | undefined, users: readonly string[]): boolean =>
  addedUser !== undefined && addedUser === users[0];

export class Mentions {
  readonly #ids: ReadonlyMap<string, string>;

  /** discordIds は GitHub の login と Discord のユーザー ID の対応。大文字・小文字は区別しない。 */
  constructor(discordIds: Readonly<Record<string, string>>) {
    this.#ids = new Map(
      Object.entries(discordIds).map(([login, id]): [string, string] => [login.toLowerCase(), id]),
    );
  }

  /** Discord の ID が分かれば Discord のメンション、分からなければ @login。 */
  of(login: string): string {
    const id = this.#idOf(login);
    if (id === undefined) {
      return `@${login}`;
    }
    return `<@${id}>`;
  }

  /** 利用者のメンションを、重複を除いて空白区切りで並べる。 */
  ofAll(logins: readonly string[]): string {
    return unique(logins)
      .map((login): string => this.of(login))
      .join(" ");
  }

  /** 本文の @login のうち、Discord の ID が分かるもの。 */
  inBody(body: string): string[] {
    return unique(
      [...body.matchAll(LOGIN_MENTION)]
        .map(([, login]): string => login ?? "")
        .filter((login): boolean => this.#idOf(login) !== undefined),
    );
  }

  /** 本文で言及された利用者を Discord で呼ぶ行。対象がいなければ空文字。 */
  line(logins: readonly string[]): string {
    const mentions = this.userIds(logins).map((id): string => `<@${id}>`);
    if (mentions.length === 0) {
      return "";
    }
    return `👥 ${mentions.join(" ")}`;
  }

  /** Discord の ID が分かる利用者の ID。 */
  userIds(logins: readonly string[]): string[] {
    return unique(logins.map((login): string => this.#idOf(login) ?? ""));
  }

  /** 最初の対象者が追加されたときだけ、全員のメンションを返す。 */
  batch(addedUser: string | undefined, users: readonly string[]): string | undefined {
    if (!isFirstAdded(addedUser, users)) {
      return undefined;
    }
    return this.ofAll(users);
  }

  #idOf(login: string): string | undefined {
    return this.#ids.get(login.toLowerCase());
  }
}
