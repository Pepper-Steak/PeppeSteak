// Discord の webhook に送信する。
import type { Mentions } from "./mentions.ts";

interface WebhookDependencies {
  readonly core: { readonly setFailed: (message: string) => void };
  readonly fetch: typeof fetch;
  readonly webhookUrl: string | undefined;
}

/** Discord のメッセージフラグ SUPPRESS_EMBEDS。本文のリンクを埋め込み表示しない。 */
const SUPPRESS_EMBEDS = 4;

/** Discord が1件のメッセージで受け付ける本文の文字数。 */
export const DISCORD_CONTENT_LIMIT = 2000;

export class DiscordWebhook {
  readonly #dependencies: WebhookDependencies;
  readonly #mentions: Mentions;

  constructor(dependencies: WebhookDependencies, mentions: Mentions) {
    this.#dependencies = dependencies;
    this.#mentions = mentions;
  }

  /** intendedMentions のうち Discord の ID が分かる利用者だけに通知が届く。 */
  async post(content: string, intendedMentions: readonly string[]): Promise<void> {
    const { core, fetch, webhookUrl } = this.#dependencies;
    if (webhookUrl === undefined || webhookUrl === "") {
      throw new Error("Discord の Webhook URL を設定してください");
    }
    const response = await fetch(webhookUrl, {
      body: JSON.stringify({
        content,
        // biome-ignore lint/style/useNamingConvention: Discord の API が定めるキー名。
        allowed_mentions: { parse: [], users: this.#mentions.userIds(intendedMentions) },
        flags: SUPPRESS_EMBEDS,
      }),
      headers: { "Content-Type": "application/json" },
      method: "POST",
    });
    if (!response.ok) {
      core.setFailed(`Discord送信失敗: ${response.status} ${await response.text()}`);
    }
  }
}
