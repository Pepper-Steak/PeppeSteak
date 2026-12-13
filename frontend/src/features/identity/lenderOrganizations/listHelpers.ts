import type { ListError, ListStatus } from "../../../components/ui/ListState/ListState.tsx";
import type { ListState } from "./lenderOrganizationTypes.ts";

const ignoreRetry = (): void => {
  // 読み込み中と表示中は再試行を使わない。
};

const noError: ListError = { message: "", onRetry: ignoreRetry };

/** 一覧の4状態（ui-guidelines）を ListState の props にする。 */
const listProps = <T>(
  state: ListState<T>,
): { readonly status: ListStatus; readonly error: ListError } => {
  if (state.status === "error") {
    return { error: { message: state.message, onRetry: state.onRetry }, status: "error" };
  }
  if (state.status === "ready" && state.items.length === 0) {
    return { error: noError, status: "empty" };
  }
  return { error: noError, status: state.status };
};

const itemsOf = <T>(state: ListState<T>): readonly T[] => {
  if (state.status === "ready") {
    return state.items;
  }
  return [];
};

export { itemsOf, listProps };
