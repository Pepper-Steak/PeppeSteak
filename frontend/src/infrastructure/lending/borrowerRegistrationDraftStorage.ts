import {
  type BorrowerRegistrationDraftStore,
  borrowerLoanDraftTerms,
  type SavedBorrowerLoanDraft,
} from "../../application/lending/borrowerRegistrationDraft.ts";

const key = (viewerId: string): string => `peppesteak:borrower-registration-draft:v1:${viewerId}`;

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === "object" && value !== null;

const parse = (raw: string): SavedBorrowerLoanDraft | undefined => {
  const parsed: unknown = JSON.parse(raw);
  if (!isRecord(parsed)) {
    return undefined;
  }
  const { savedAt, terms } = parsed;
  if (!isRecord(terms) || typeof savedAt !== "string" || !Number.isFinite(Date.parse(savedAt))) {
    return undefined;
  }

  const { cpuCores, expiresAt, instanceCount, memoryMiB, publicNameCount, storageGiB } = terms;
  if (
    typeof cpuCores !== "string" ||
    typeof expiresAt !== "string" ||
    typeof instanceCount !== "string" ||
    typeof memoryMiB !== "string" ||
    typeof publicNameCount !== "string" ||
    typeof storageGiB !== "string"
  ) {
    return undefined;
  }

  return {
    savedAt,
    terms: { cpuCores, expiresAt, instanceCount, memoryMiB, publicNameCount, storageGiB },
  };
};

/** 同じタブでの再読込にだけ残す。保存が使えなくても入力は続けられる。 */
export const browserBorrowerRegistrationDraft: BorrowerRegistrationDraftStore = {
  clear: (viewerId: string): void => {
    try {
      globalThis.sessionStorage.removeItem(key(viewerId));
    } catch {
      // 保存を禁止したブラウザでは操作を続ける。
    }
  },
  read: (viewerId: string): SavedBorrowerLoanDraft | undefined => {
    try {
      const raw = globalThis.sessionStorage.getItem(key(viewerId));
      if (raw === null) {
        return undefined;
      }
      return parse(raw);
    } catch {
      return undefined;
    }
  },
  save: (viewerId: string, { terms, savedAt }: SavedBorrowerLoanDraft): boolean => {
    try {
      globalThis.sessionStorage.setItem(
        key(viewerId),
        JSON.stringify({ savedAt, terms: borrowerLoanDraftTerms(terms) }),
      );
      return true;
    } catch {
      return false;
    }
  },
};
