const mibPerGib = 1024;
const decimal = /^\d+(?:\.\d+)?$/u;

/** API は MiB を保持し、画面だけ GiB で表示する。 */
export const hostMemoryGiB = (mib: number): number => mib / mibPerGib;

/** MiB に丸めず戻せる入力だけを送信する。 */
export const hostMemoryMiB = (gib: string): number => {
  const raw = gib.trim();
  if (!decimal.test(raw)) {
    return Number.NaN;
  }
  return Number(raw) * mibPerGib;
};
