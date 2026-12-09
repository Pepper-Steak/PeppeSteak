import type { ApplicationDraft } from "../../domain/identity/organization.ts";

export interface SavedApplicationDraft {
  readonly draft: ApplicationDraft;
  /** 下書きを残した時刻（ISO 8601）。 */
  readonly savedAt: string;
}

/** 組織の申請の下書きを、利用者ごとにブラウザへ残す port。 */
export interface OrganizationDraftStore {
  readonly read: (viewerId: string) => SavedApplicationDraft | undefined;
  readonly save: (viewerId: string, draft: SavedApplicationDraft) => void;
  readonly clear: (viewerId: string) => void;
}
