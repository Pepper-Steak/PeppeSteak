/** 貸出の上限（API の Quota）。メモリは MiB で持つ。 */
interface LendingLimits {
  readonly cpuCores: number;
  readonly memoryMiB: number;
  readonly storageGiB: number;
  readonly instanceCount: number;
  readonly publicNameCount: number;
}

/** 画面で入力する上限と期限。メモリは GiB、期限は日付（YYYY-MM-DD）。 */
interface LendingTermsInput {
  readonly cpuCores: string;
  readonly memoryGiB: string;
  readonly storageGiB: string;
  readonly instanceCount: string;
  readonly publicNameCount: string;
  readonly expiresOn: string;
}

type LendingTermsField = keyof LendingTermsInput;
type LendingTermsProblem = "invalid" | "past";
type LendingTermsErrors = Partial<Record<LendingTermsField, LendingTermsProblem>>;

type LendingTermsResult =
  | { readonly valid: true; readonly limits: LendingLimits; readonly expiresAt: string }
  | { readonly valid: false; readonly errors: LendingTermsErrors };

type CountField = Exclude<LendingTermsField, "expiresOn">;

const mibPerGib = 1024;
const integerPattern = /^\d+$/u;
const datePattern = /^\d{4}-\d{2}-\d{2}$/u;
const japanUtcOffsetHours = 9;
const minutesPerHour = 60;
const millisecondsPerMinute = 60_000;
const japanOffsetMilliseconds: number =
  japanUtcOffsetHours * minutesPerHour * millisecondsPerMinute;

const countFields: readonly CountField[] = [
  "cpuCores",
  "memoryGiB",
  "storageGiB",
  "instanceCount",
  "publicNameCount",
];

const minimums: Readonly<Record<CountField, number>> = {
  cpuCores: 1,
  instanceCount: 1,
  memoryGiB: 1,
  publicNameCount: 0,
  storageGiB: 1,
};

const parseCount = (value: string, minimum: number): number | undefined => {
  const trimmed = value.trim();
  if (!integerPattern.test(trimmed)) {
    return undefined;
  }
  const parsed = Number(trimmed);
  if (!Number.isSafeInteger(parsed) || parsed < minimum) {
    return undefined;
  }
  return parsed;
};

/** 期限の日の終わり（日本時間の 23:59:59）を UTC の ISO 文字列にする。 */
const endOfDayInJapan = (date: string): string | undefined => {
  if (!datePattern.test(date)) {
    return undefined;
  }
  const end = new Date(`${date}T23:59:59+09:00`);
  if (Number.isNaN(end.getTime())) {
    return undefined;
  }
  if (new Date(end.getTime() + japanOffsetMilliseconds).toISOString().slice(0, 10) !== date) {
    return undefined;
  }
  return end.toISOString();
};

const expiryProblem = (
  expiresAt: string | undefined,
  now: Date,
): LendingTermsProblem | undefined => {
  if (expiresAt === undefined) {
    return "invalid";
  }
  if (new Date(expiresAt).getTime() <= now.getTime()) {
    return "past";
  }
  return undefined;
};

const parseCounts = (
  input: LendingTermsInput,
): {
  readonly counts: Partial<Record<CountField, number>>;
  readonly errors: LendingTermsErrors;
} => {
  const counts: Partial<Record<CountField, number>> = {};
  const errors: LendingTermsErrors = {};
  for (const field of countFields) {
    const parsed = parseCount(input[field], minimums[field]);
    if (parsed === undefined) {
      errors[field] = "invalid";
    } else {
      counts[field] = parsed;
    }
  }
  return { counts, errors };
};

const toLimits = (counts: Partial<Record<CountField, number>>): LendingLimits => ({
  cpuCores: counts.cpuCores ?? 0,
  instanceCount: counts.instanceCount ?? 0,
  memoryMiB: (counts.memoryGiB ?? 0) * mibPerGib,
  publicNameCount: counts.publicNameCount ?? 0,
  storageGiB: counts.storageGiB ?? 0,
});

/** 入力を確かめて API の値にする。now は呼び出し元から受け取る。 */
const toLendingTerms = (input: LendingTermsInput, now: Date): LendingTermsResult => {
  const { counts, errors } = parseCounts(input);
  const expiresAt = endOfDayInJapan(input.expiresOn.trim());
  const expiry = expiryProblem(expiresAt, now);
  if (expiry !== undefined) {
    errors.expiresOn = expiry;
  }
  if (Object.keys(errors).length > 0 || expiresAt === undefined) {
    return { errors, valid: false };
  }
  return { expiresAt, limits: toLimits(counts), valid: true };
};

interface LendingTermsPatch {
  readonly expiresAt?: string;
  readonly limits?: LendingLimits;
}

interface CurrentTerms {
  readonly expiresAt: string;
  readonly limits: LendingLimits;
}

type LendingTermsPatchResult =
  | { readonly kind: "unchanged" }
  | { readonly kind: "invalid"; readonly errors: LendingTermsErrors }
  | { readonly kind: "ready"; readonly patch: LendingTermsPatch };

const lendingTermsInput = ({ expiresAt, limits }: CurrentTerms): LendingTermsInput => ({
  cpuCores: String(limits.cpuCores),
  expiresOn: new Date(Date.parse(expiresAt) + japanOffsetMilliseconds).toISOString().slice(0, 10),
  instanceCount: String(limits.instanceCount),
  memoryGiB: String(limits.memoryMiB / mibPerGib),
  publicNameCount: String(limits.publicNameCount),
  storageGiB: String(limits.storageGiB),
});

const toChangedCount = (field: CountField, count: number): number => {
  if (field === "memoryGiB") {
    return count * mibPerGib;
  }
  return count;
};

const countKey = (field: CountField): keyof LendingLimits => {
  if (field === "memoryGiB") {
    return "memoryMiB";
  }
  return field;
};

const changedCount = (
  field: CountField,
  value: string,
  previous: string,
): number | "invalid" | undefined => {
  if (value.trim() === previous) {
    return undefined;
  }
  const parsed = parseCount(value, minimums[field]);
  if (parsed === undefined) {
    return "invalid";
  }
  const count = toChangedCount(field, parsed);
  if (!Number.isSafeInteger(count)) {
    return "invalid";
  }
  return count;
};

const changedLimits = (
  input: LendingTermsInput,
  base: LendingTermsInput,
  limits: LendingLimits,
): { readonly errors: LendingTermsErrors; readonly limits: LendingLimits | undefined } => {
  const updated = { ...limits };
  const errors: LendingTermsErrors = {};
  for (const field of countFields) {
    const count = changedCount(field, input[field], base[field]);
    if (count === "invalid") {
      errors[field] = "invalid";
    } else if (count !== undefined) {
      updated[countKey(field)] = count;
    }
  }
  return limitsResult(limits, errors, updated);
};

const limitsResult = (
  previous: LendingLimits,
  errors: LendingTermsErrors,
  limits: LendingLimits,
): { readonly errors: LendingTermsErrors; readonly limits: LendingLimits | undefined } => {
  if (countFields.some((field) => previous[countKey(field)] !== limits[countKey(field)])) {
    return { errors, limits };
  }
  return { errors, limits: undefined };
};

const changedExpiry = (
  input: string,
  previous: string,
  now: Date,
): {
  readonly expiresAt: string | undefined;
  readonly problem: LendingTermsProblem | undefined;
} => {
  if (input.trim() === previous) {
    return { expiresAt: undefined, problem: undefined };
  }
  const expiresAt = endOfDayInJapan(input.trim());
  return { expiresAt, problem: expiryProblem(expiresAt, now) };
};

/** 既存の値のうち変更したものだけを検証する。期限を変えなければ元の時刻を保つ。 */
const toLendingTermsPatch = (
  current: CurrentTerms,
  input: LendingTermsInput,
  now: Date,
): LendingTermsPatchResult => {
  const base = lendingTermsInput(current);
  const counts = changedLimits(input, base, current.limits);
  const expiry = changedExpiry(input.expiresOn, base.expiresOn, now);
  if (expiry.problem !== undefined) {
    counts.errors.expiresOn = expiry.problem;
  }
  if (Object.keys(counts.errors).length > 0) {
    return { errors: counts.errors, kind: "invalid" };
  }
  return asPatchResult(counts.limits, expiry.expiresAt);
};

const asPatchResult = (
  limits: LendingLimits | undefined,
  expiresAt: string | undefined,
): LendingTermsPatchResult => {
  const patch: { expiresAt?: string; limits?: LendingLimits } = {};
  if (limits !== undefined) {
    patch.limits = limits;
  }
  if (expiresAt !== undefined) {
    patch.expiresAt = expiresAt;
  }
  if (patch.limits === undefined && patch.expiresAt === undefined) {
    return { kind: "unchanged" };
  }
  return { kind: "ready", patch };
};

export type {
  LendingLimits,
  LendingTermsErrors,
  LendingTermsField,
  LendingTermsInput,
  LendingTermsPatch,
  LendingTermsPatchResult,
  LendingTermsProblem,
  LendingTermsResult,
};
export { lendingTermsInput, toLendingTerms, toLendingTermsPatch };
