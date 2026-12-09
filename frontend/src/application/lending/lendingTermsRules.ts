import {
  toLendingTerms as domainToLendingTerms,
  type LendingLimits as Limits,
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

export type {
  LendingLimits,
  LendingTermsErrors,
  LendingTermsField,
  LendingTermsInput,
  LendingTermsResult,
};
export { toLendingTerms };
