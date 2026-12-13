/** 途中の貸出条件だけを保存する。招待情報や相手のメモは永続化しない。 */
export interface BorrowerLoanDraft {
  readonly cpuCores: string;
  readonly expiresAt: string;
  readonly instanceCount: string;
  readonly memoryMiB: string;
  readonly publicNameCount: string;
  readonly storageGiB: string;
}

export interface SavedBorrowerLoanDraft {
  readonly terms: BorrowerLoanDraft;
  readonly savedAt: string;
}

export interface BorrowerRegistrationDraftStore {
  readonly read: (viewerId: string) => SavedBorrowerLoanDraft | undefined;
  readonly save: (viewerId: string, draft: SavedBorrowerLoanDraft) => boolean;
  readonly clear: (viewerId: string) => void;
}

/** 構造型に余計なデータがあっても、保存対象はこの6欄だけに絞る。 */
export const borrowerLoanDraftTerms = ({
  cpuCores,
  expiresAt,
  instanceCount,
  memoryMiB,
  publicNameCount,
  storageGiB,
}: BorrowerLoanDraft): BorrowerLoanDraft => ({
  cpuCores,
  expiresAt,
  instanceCount,
  memoryMiB,
  publicNameCount,
  storageGiB,
});
