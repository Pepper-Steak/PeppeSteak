import type { QueryClient, QueryKey } from "@tanstack/react-query";
import { unwrapApiResult } from "../../../api/apiErrors.ts";
import type { instanceApi } from "../../../api/compute.ts";

interface KeyLookupState {
  readonly canBeginKeyLookupUpdate: () => boolean;
  readonly finishKeyLookupUpdate: () => void;
  readonly setActionError: (message: string | undefined) => void;
}

interface KeyLookupDependencies {
  readonly client: QueryClient;
  readonly compute: Pick<typeof instanceApi, "updateKeyLookup">;
  readonly instanceId: string;
  readonly instanceKey: QueryKey;
  readonly state: KeyLookupState;
}

const keyLookupErrorMessage = (error: unknown): string => {
  if (error instanceof Error) {
    return error.message;
  }
  return "鍵の照会設定を変更できませんでした。";
};

export const updateInstanceKeyLookup = async (
  dependencies: KeyLookupDependencies,
  isEnabled: boolean,
): Promise<void> => {
  if (!dependencies.state.canBeginKeyLookupUpdate()) {
    return;
  }
  dependencies.state.setActionError(undefined);
  try {
    const updated = unwrapApiResult(
      await dependencies.compute.updateKeyLookup(dependencies.instanceId, isEnabled),
    );
    dependencies.client.setQueryData(dependencies.instanceKey, updated);
  } catch (error) {
    dependencies.state.setActionError(keyLookupErrorMessage(error));
  } finally {
    dependencies.state.finishKeyLookupUpdate();
  }
};
