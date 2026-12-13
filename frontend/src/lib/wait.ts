interface WaitSignal {
  readonly aborted: boolean;
  readonly addEventListener: (type: "abort", listener: () => void) => void;
  readonly removeEventListener: (type: "abort", listener: () => void) => void;
}

export const wait = (milliseconds: number, signal?: WaitSignal): Promise<void> =>
  new Promise<void>((resolve) => {
    const finish = (): void => {
      globalThis.clearTimeout(timer);
      signal?.removeEventListener("abort", finish);
      resolve();
    };
    const timer = globalThis.setTimeout(finish, milliseconds);
    signal?.addEventListener("abort", finish);
    if (signal?.aborted === true) {
      finish();
    }
  });

export type { WaitSignal };
