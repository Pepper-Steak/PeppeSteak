import type { QueryClient, QueryKey } from "@tanstack/react-query";
import type { NavigateFunction } from "react-router";
import type { ComputeUseCases } from "../../../application/compute/instances.ts";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { Operation, SubmitOperation } from "../../../application/operation/operation.ts";
import type { PollingResult } from "../../../application/operation/pollOperation.ts";
import { isDefinitiveApiRejection, unwrapApiResult } from "../../api/apiErrors.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";
import type { useOperationPolling } from "../../query/useOperationPolling.ts";
import { updateInstanceKeyLookup } from "./instanceDetailKeyLookup.ts";
import type { ReadyInstanceDetailProps } from "./instanceDetailTypes.ts";

const pollIntervalMs = 3000;
const pollTimeoutMs = 120_000;

type ActionKind = "start" | "stop" | "delete";
type SetActionError = (message: string | undefined) => void;

interface ActionState {
  readonly busy: boolean;
  readonly busyRef: { current: boolean };
  readonly setBusy: (busy: boolean) => void;
  readonly confirmingDelete: boolean;
  readonly setConfirmingDelete: (confirming: boolean) => void;
  readonly actionError: string | undefined;
  readonly setActionError: SetActionError;
  readonly stopped: boolean;
  readonly setStopped: (stopped: boolean) => void;
  readonly submissionCommandsRef: { current: Map<ActionKind, SubmitOperation> };
  readonly keyLookupBusy: boolean;
  readonly canBeginKeyLookupUpdate: () => boolean;
  readonly finishKeyLookupUpdate: () => void;
}

interface ActionDependencies {
  readonly owner: BorrowerOwner | undefined;
  readonly instanceId: string;
  readonly instanceKey: QueryKey;
  readonly compute: ComputeUseCases;
  readonly poll: ReturnType<typeof useOperationPolling>;
  readonly client: QueryClient;
  readonly navigate: NavigateFunction;
  readonly onDeleteStarted: () => void;
  readonly onDeleteFailed: () => void;
  readonly state: ActionState;
}

interface ResultOptions {
  readonly result: PollingResult;
  readonly kind: ActionKind;
  readonly setActionError: SetActionError;
  readonly setStopped: (stopped: boolean) => void;
  readonly navigate: NavigateFunction;
}

interface RunOperationOptions {
  readonly command: SubmitOperation;
  readonly kind: ActionKind;
  readonly busyRef: { current: boolean };
  readonly setBusy: (busy: boolean) => void;
  readonly setActionError: SetActionError;
  readonly setStopped: (stopped: boolean) => void;
  readonly poll: ReturnType<typeof useOperationPolling>;
  readonly affectedKeys: readonly QueryKey[];
  readonly navigate: NavigateFunction;
  readonly onFinished: (result: PollingResult) => void;
  readonly onRejected: () => void;
  readonly onDeleteFailed: () => void;
  readonly onStarted?: (() => Promise<void>) | undefined;
}

type RunOperation = (createCommand: () => SubmitOperation, kind: ActionKind) => Promise<void>;

type InstanceDetailActions = Pick<
  ReadyInstanceDetailProps,
  | "busy"
  | "confirmingDelete"
  | "actionError"
  | "stopped"
  | "keyLookupBusy"
  | "onStart"
  | "onStop"
  | "onDelete"
  | "onConfirmDelete"
  | "onCancelDelete"
  | "onToggleKeyLookup"
  | "onUndoStop"
>;

const affectedQueryKeys = (
  owner: BorrowerOwner,
  instanceKey: QueryKey,
  kind: ActionKind,
): readonly QueryKey[] => {
  const ownerKeys: readonly QueryKey[] = [
    ownerQueryKey("compute", owner, "instances"),
    ownerQueryKey("lending", owner, "operations"),
    ownerQueryKey("lending", owner, "home"),
  ];
  if (kind === "delete") {
    return ownerKeys;
  }
  return [instanceKey, ...ownerKeys];
};

const errorMessage = (error: unknown, fallback: string): string => {
  if (error instanceof Error) {
    return error.message;
  }
  return fallback;
};

type PollingFailureMessage =
  | "操作の進み具合を取得できませんでした。操作履歴を確認してください。"
  | "操作が完了しませんでした。操作履歴を確認してください。"
  | undefined;

const pollingFailure = (result: PollingResult): PollingFailureMessage => {
  if (result.kind === "aborted") {
    return undefined;
  }
  if (result.kind === "unavailable") {
    return "操作の進み具合を取得できませんでした。操作履歴を確認してください。";
  }
  if (result.operation.status !== "succeeded") {
    return "操作が完了しませんでした。操作履歴を確認してください。";
  }
  return undefined;
};

const handlePollingResult = async (options: ResultOptions): Promise<void> => {
  const failure = pollingFailure(options.result);
  if (failure !== undefined) {
    options.setActionError(failure);
    return;
  }
  if (options.result.kind !== "finished") {
    return;
  }
  if (options.kind === "stop") {
    options.setStopped(true);
  }
  if (options.kind === "delete") {
    await options.navigate("/borrower/vms", { replace: true });
  }
};

const submitAndPoll = async (options: RunOperationOptions): Promise<PollingResult> => {
  let operation: Operation;
  try {
    operation = unwrapApiResult(await options.command());
  } catch (error) {
    if (isDefinitiveApiRejection(error)) {
      options.onRejected();
    }
    throw error;
  }
  return options.poll(
    operation,
    { intervalMs: pollIntervalMs, timeoutMs: pollTimeoutMs },
    options.affectedKeys,
  );
};

const pauseInstanceRefresh = async (
  dependencies: ActionDependencies,
  kind: ActionKind,
): Promise<void> => {
  if (kind !== "delete") {
    return;
  }
  dependencies.onDeleteStarted();
  await dependencies.client.cancelQueries({ exact: true, queryKey: dependencies.instanceKey });
};

const executeOperation = async (options: RunOperationOptions): Promise<void> => {
  await options.onStarted?.();
  const result = await submitAndPoll(options);
  if (result.kind === "finished") {
    options.onFinished(result);
  } else {
    options.onDeleteFailed();
  }
  await handlePollingResult({ ...options, result });
};

const runOperation = async (options: RunOperationOptions): Promise<void> => {
  if (options.busyRef.current) {
    return;
  }
  options.setBusy(true);
  options.setActionError(undefined);
  try {
    await executeOperation(options);
  } catch (error) {
    options.onDeleteFailed();
    options.setActionError(errorMessage(error, "操作を受け付けられませんでした。"));
  } finally {
    options.setBusy(false);
  }
};

const cachedCommand = (
  kind: ActionKind,
  createCommand: () => SubmitOperation,
  state: ActionState,
): SubmitOperation => {
  const commands = state.submissionCommandsRef.current;
  const existing = commands.get(kind);
  if (existing !== undefined) {
    return existing;
  }
  const command = createCommand();
  commands.clear();
  commands.set(kind, command);
  return command;
};

const clearCachedCommand = (kind: ActionKind, state: ActionState): void => {
  state.submissionCommandsRef.current.delete(kind);
};

const createRunOperation =
  (dependencies: ActionDependencies): RunOperation =>
  (createCommand: () => SubmitOperation, kind: ActionKind): Promise<void> => {
    if (dependencies.owner === undefined) {
      dependencies.state.setActionError("表示できる持ち主がありません。");
      return Promise.resolve();
    }
    const keys = affectedQueryKeys(dependencies.owner, dependencies.instanceKey, kind);
    const command = cachedCommand(kind, createCommand, dependencies.state);
    const onFinished = (result: PollingResult): void => {
      clearCachedCommand(kind, dependencies.state);
      if (kind === "delete" && result.operation.status !== "succeeded") {
        dependencies.onDeleteFailed();
      }
    };
    const onRejected = (): void => {
      clearCachedCommand(kind, dependencies.state);
    };
    return runOperation({
      affectedKeys: keys,
      busyRef: dependencies.state.busyRef,
      command,
      kind,
      navigate: dependencies.navigate,
      onFinished,
      onRejected,
      onDeleteFailed: (): void => {
        if (kind === "delete") {
          dependencies.onDeleteFailed();
        }
      },
      onStarted: async (): Promise<void> => pauseInstanceRefresh(dependencies, kind),
      poll: dependencies.poll,
      setActionError: dependencies.state.setActionError,
      setBusy: dependencies.state.setBusy,
      setStopped: dependencies.state.setStopped,
    });
  };

const createActionHandlers = (dependencies: ActionDependencies): InstanceDetailActions => {
  const run = createRunOperation(dependencies);
  const start = async (): Promise<void> => {
    dependencies.state.setStopped(false);
    await run(() => dependencies.compute.startInstance(dependencies.instanceId), "start");
  };
  const stop = (): Promise<void> =>
    run(() => dependencies.compute.stopInstance(dependencies.instanceId), "stop");
  const remove = (): Promise<void> =>
    run(() => dependencies.compute.deleteInstance(dependencies.instanceId), "delete");
  const cancelDelete = (): void => dependencies.state.setConfirmingDelete(false);
  const beginDelete = (): void => dependencies.state.setConfirmingDelete(true);
  return {
    actionError: dependencies.state.actionError,
    busy: dependencies.state.busy,
    confirmingDelete: dependencies.state.confirmingDelete,
    keyLookupBusy: dependencies.state.keyLookupBusy,
    onCancelDelete: cancelDelete,
    onConfirmDelete: remove,
    onDelete: beginDelete,
    onStart: start,
    onStop: stop,
    onToggleKeyLookup: (isEnabled: boolean): Promise<void> =>
      updateInstanceKeyLookup(
        {
          client: dependencies.client,
          compute: dependencies.compute,
          instanceId: dependencies.instanceId,
          instanceKey: dependencies.instanceKey,
          state: dependencies.state,
        },
        isEnabled,
      ),
    onUndoStop: start,
    stopped: dependencies.state.stopped,
  };
};

export type { ActionKind, ActionState, InstanceDetailActions };
export { createActionHandlers };
