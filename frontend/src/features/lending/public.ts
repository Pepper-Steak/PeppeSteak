import type {
  ConsoleLendingStatus as _ConsoleLendingStatus,
  ConsoleReads as _ConsoleReads,
  Lending as _Lending,
} from "./consoleReads.ts";
import { instanceCreationAvailability as _instanceCreationAvailability } from "./instanceCreationAvailability.ts";
import type {
  LendingAdminPort as _LendingAdminPort,
  LendingSummary as _LendingSummary,
  LendingTerms as _LendingTerms,
  OngoingLendingStatus as _OngoingLendingStatus,
} from "./lendingAdmin.ts";
import { organizationLendingStatuses as _organizationLendingStatuses } from "./lendingAdmin.ts";
import type {
  LendingLimits as _LendingLimits,
  LendingTermsErrors as _LendingTermsErrors,
  LendingTermsField as _LendingTermsField,
  LendingTermsInput as _LendingTermsInput,
  LendingTermsResult as _LendingTermsResult,
} from "./lendingTerms.ts";
import { toLendingTerms as _toLendingTerms } from "./lendingTerms.ts";

export type ConsoleLendingStatus = _ConsoleLendingStatus;
export type ConsoleReads = _ConsoleReads;
export type Lending = _Lending;
export type LendingAdminPort = _LendingAdminPort;
export type LendingSummary = _LendingSummary;
export type LendingTerms = _LendingTerms;
export type OngoingLendingStatus = _OngoingLendingStatus;
export type LendingLimits = _LendingLimits;
export type LendingTermsErrors = _LendingTermsErrors;
export type LendingTermsField = _LendingTermsField;
export type LendingTermsInput = _LendingTermsInput;
export type LendingTermsResult = _LendingTermsResult;
export const instanceCreationAvailability: typeof _instanceCreationAvailability =
  _instanceCreationAvailability;
export const organizationLendingStatuses: typeof _organizationLendingStatuses =
  _organizationLendingStatuses;
export const toLendingTerms: typeof _toLendingTerms = _toLendingTerms;
