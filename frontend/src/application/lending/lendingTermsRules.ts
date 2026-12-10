import {
  lendingTermsInput as domainLendingTermsInput,
  toLendingTerms as domainToLendingTerms,
  toLendingTermsPatch as domainToLendingTermsPatch,
  type LendingLimits as Limits,
  type LendingTermsPatch as Patch,
  type LendingTermsPatchResult as PatchResult,
  type LendingTermsErrors as TermsErrors,
  type LendingTermsField as TermsField,
  type LendingTermsInput as TermsInput,
  type LendingTermsResult as TermsResult,
} from "../../domain/lending/lendingTerms.ts";

type LendingLimits = Limits;
type LendingTermsErrors = TermsErrors;
type LendingTermsField = TermsField;
type LendingTermsInput = TermsInput;
type LendingTermsResult = TermsResult;

/** 画面で入力した上限と期限を確かめて API の値にする（domain の規則を画面に公開する）。 */
const toLendingTerms = (input: LendingTermsInput, now: Date): LendingTermsResult =>
  domainToLendingTerms(input, now);

type LendingTermsPatch = Patch;
type LendingTermsPatchResult = PatchResult;
const lendingTermsInput = (
  current: Parameters<typeof domainLendingTermsInput>[0],
): LendingTermsInput => domainLendingTermsInput(current);
const toLendingTermsPatch = (
  current: Parameters<typeof domainToLendingTermsPatch>[0],
  input: LendingTermsInput,
  now: Date,
): LendingTermsPatchResult => domainToLendingTermsPatch(current, input, now);

export type {
  LendingLimits,
  LendingTermsErrors,
  LendingTermsField,
  LendingTermsInput,
  LendingTermsPatch,
  LendingTermsPatchResult,
  LendingTermsResult,
};
export { lendingTermsInput, toLendingTerms, toLendingTermsPatch };
