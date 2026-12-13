import { readStoredValue, storeValue } from "../../../lib/browserStorage.ts";
import type { GoogleAccountMode } from "../organization.ts";
import type { OrganizationDraftStore, SavedApplicationDraft } from "../organizationDraft.ts";

const draftKey = (viewerId: string): string => `peppesteak:organization-draft:${viewerId}`;

interface StoredDraft {
  readonly draft?: {
    readonly name?: unknown;
    readonly purpose?: unknown;
    readonly googleMode?: unknown;
    readonly domain?: unknown;
  };
  readonly savedAt?: unknown;
}

const isStoredDraft = (value: unknown): value is StoredDraft =>
  typeof value === "object" && value !== null;

const isMode = (value: unknown): value is GoogleAccountMode =>
  value === "invited_only" || value === "workspace";

const parseDraft = (raw: string): SavedApplicationDraft | undefined => {
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    return undefined;
  }
  if (
    !isStoredDraft(parsed) ||
    typeof parsed.draft !== "object" ||
    parsed.draft === null ||
    typeof parsed.savedAt !== "string"
  ) {
    return undefined;
  }
  const { name, purpose, googleMode, domain } = parsed.draft;
  if (
    typeof name !== "string" ||
    typeof purpose !== "string" ||
    typeof domain !== "string" ||
    !isMode(googleMode)
  ) {
    return undefined;
  }
  return { draft: { domain, googleMode, name, purpose }, savedAt: parsed.savedAt };
};

/** 下書きは localStorage に置く。保存できないブラウザでも画面の操作は続けられる。 */
export const browserOrganizationDraftStore: OrganizationDraftStore = {
  clear: (viewerId: string): void => {
    storeValue("localStorage", draftKey(viewerId));
  },
  read: (viewerId: string): SavedApplicationDraft | undefined => {
    const raw = readStoredValue("localStorage", draftKey(viewerId));
    if (raw === undefined) {
      return undefined;
    }
    return parseDraft(raw);
  },
  save: (viewerId: string, draft: SavedApplicationDraft): void => {
    storeValue("localStorage", draftKey(viewerId), JSON.stringify(draft));
  },
};
