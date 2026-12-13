/** 処理中のものがある間、一覧や詳細を取り直す間隔。 */
const activeRefetchIntervalMs = 3000;

type RefetchSchedule = typeof activeRefetchIntervalMs | false;

interface QuerySnapshot<Data> {
  readonly state: { readonly data: Data | undefined };
}

/** 取得済みの値が条件を満たす間だけ、TanStack Query の `refetchInterval` で取り直す。 */
const refetchWhile =
  <Data>(isActive: (data: Data) => boolean) =>
  ({ state }: QuerySnapshot<Data>): RefetchSchedule => {
    if (state.data !== undefined && isActive(state.data)) {
      return activeRefetchIntervalMs;
    }
    return false;
  };

export { activeRefetchIntervalMs, refetchWhile };
