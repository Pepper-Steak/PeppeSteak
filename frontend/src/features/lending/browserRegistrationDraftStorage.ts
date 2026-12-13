import { readStoredValue, storeValue } from "../../lib/browserStorage.ts";
import {
  type BorrowerRegistrationDraftStore,
  borrowerLoanDraftTerms,
  type SavedBorrowerLoanDraft,
} from "./borrowerRegistrationDraft.ts";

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

/** 組織の申請と同じく、タブを閉じてもブラウザに下書きを残す。 */
export const browserBorrowerRegistrationDraft: BorrowerRegistrationDraftStore = {
  clear: (viewerId: string): void => {
    storeValue("localStorage", key(viewerId));
  },
  read: (viewerId: string): SavedBorrowerLoanDraft | undefined => {
    try {
      const raw = readStoredValue("localStorage", key(viewerId));
      if (raw === undefined) {
        return undefined;
      }
      return parse(raw);
    } catch {
      return undefined;
    }
  },
  save: (viewerId: string, { terms, savedAt }: SavedBorrowerLoanDraft): boolean =>
    storeValue(
      "localStorage",
      key(viewerId),
      JSON.stringify({ savedAt, terms: borrowerLoanDraftTerms(terms) }),
    ) === "saved",
};
