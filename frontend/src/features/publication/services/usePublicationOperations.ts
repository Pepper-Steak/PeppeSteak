// biome-ignore-all lint/security/noSecrets: Japanese display copy is not a credential.
import { type QueryKey, useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { ApiQueryError, apiFailureMessage, httpStatus } from "../../../api/apiErrors.ts";
import type { ApiFailure } from "../../../api/client.ts";
import {
  type PublicationInput,
  type PublicEndpointDetail,
  publicationActionApi,
} from "../../../api/publication.ts";
import type { BorrowerOwner } from "../../identity/public.ts";
import type { Operation, PollOperation, SubmitOperation } from "../../operation/public.ts";
import {
  generateIdempotencyKey,
  prepareOperationSubmission,
  runOperation,
  useOperationPolling,
} from "../../operation/public.ts";
import { readiness } from "../readiness.ts";
import type { PublicationNotice } from "./publicationProps.ts";
import { failureNotice } from "./publicationViewState.ts";

const timeoutMs = 300_000;

interface PublicationAction {
  readonly submit: SubmitOperation;
  readonly key: string;
  readonly removed?: PublicationInput | undefined;
}

interface SubmissionResult {
  readonly notice?: PublicationNotice | undefined;
  readonly undo?: PublicationInput | undefined;
}

interface PublicationOperations {
  readonly error: ApiFailure | undefined;
  readonly isBusy: boolean;
  readonly notice: PublicationNotice | undefined;
  readonly operation: Operation | undefined;
  readonly register: (input: PublicationInput) => void;
  readonly remove: (endpoint: PublicEndpointDetail) => void;
  readonly undo: (() => void) | undefined;
}

const afterCreate = async (id: string): Promise<SubmissionResult> => {
  const result = await publicationActionApi.get(id);
  if (result.kind === "success" && readiness(result.data) === "ready") {
    return { notice: { kind: "success", title: "公開サービスが利用可能になりました。" } };
  }
  if (result.kind === "success" && readiness(result.data) === "failed") {
    return { notice: { kind: "error", title: "公開サービスの確認で問題が見つかりました。" } };
  }
  return {
    notice: {
      kind: "note",
      title: "登録が完了しました。公開サービスの準備状況を一覧で確認してください。",
    },
  };
};

const afterRemove = async (
  listNames: typeof publicationActionApi.names,
  borrowerId: string,
  removed: PublicationInput,
): Promise<SubmissionResult> => {
  const result = await listNames(borrowerId);
  const notice = { kind: "success", title: "公開を解除しました。" } as const;
  if (
    result.kind === "success" &&
    result.data.some(({ name, status }) => name === removed.publicName && status === "held")
  ) {
    return { notice, undo: removed };
  }
  return { notice };
};

type OperationResult = Awaited<ReturnType<ReturnType<typeof useOperationPolling>>>;

const pendingResult = (result: OperationResult): SubmissionResult | undefined => {
  if (result.kind === "aborted") {
    return {};
  }
  if (result.kind === "unavailable") {
    throw new ApiQueryError(result.error);
  }
  if (result.kind === "timedOut") {
    return {
      notice: {
        kind: "note",
        title: "現在の状況を確認できません。再読み込みして状態を確認してください。",
      },
    };
  }
  return undefined;
};

const finishOperation = (
  result: OperationResult,
  ownerId: string,
  removed: PublicationInput | undefined,
): Promise<SubmissionResult> | SubmissionResult => {
  const pending = pendingResult(result);
  if (pending !== undefined) {
    return pending;
  }
  if (result.operation.status !== "succeeded") {
    return { notice: failureNotice(result.operation) };
  }
  if (removed !== undefined) {
    return afterRemove(publicationActionApi.names, ownerId, removed);
  }
  return afterCreate(result.operation.target.id);
};

const requiresReconcile = (failure: ApiFailure): boolean =>
  failure.kind !== "network" && failure.status === httpStatus.notFound;

const mutationFailureMessage = (failure: ApiFailure): string => {
  if (requiresReconcile(failure)) {
    return "対象が見つかりません。最新の一覧を確認してください。";
  }
  return apiFailureMessage(failure);
};

const mutationResult = (
  error: Error | null,
  data: SubmissionResult | undefined,
): Pick<PublicationOperations, "error" | "notice"> => {
  if (error instanceof ApiQueryError) {
    return {
      error: error.failure,
      notice: { kind: "error", title: mutationFailureMessage(error.failure) },
    };
  }
  return { error: undefined, notice: data?.notice };
};

interface RequestState {
  action: PublicationAction | undefined;
  active: boolean;
}

const prepareAction = (
  previous: PublicationAction | undefined,
  key: string,
  command: Parameters<typeof prepareOperationSubmission>[1],
  removed: PublicationInput | undefined,
): PublicationAction => {
  if (previous?.key === key) {
    return previous;
  }
  return { key, removed, submit: prepareOperationSubmission(generateIdempotencyKey, command) };
};

interface NewPublicationAction {
  readonly key: string;
  readonly command: Parameters<typeof prepareOperationSubmission>[1];
  readonly removed?: PublicationInput;
}

const submitPublication = (
  state: RequestState,
  mutate: (action: PublicationAction) => void,
  { key, command, removed }: NewPublicationAction,
): void => {
  if (state.active) {
    return;
  }
  const action = prepareAction(state.action, key, command, removed);
  state.action = action;
  state.active = true;
  mutate(action);
};

const usePublicationOperations = (
  owner: BorrowerOwner,
  affectedKeys: readonly QueryKey[],
  pollOperation: PollOperation,
): PublicationOperations => {
  const poll = useOperationPolling(pollOperation);
  const queryClient = useQueryClient();
  const [operation, setOperation] = useState<Operation | undefined>();
  const requestRef = useRef<RequestState>({ action: undefined, active: false });
  const mutation = useMutation({
    mutationFn: async ({ submit, removed }: PublicationAction): Promise<SubmissionResult> => {
      setOperation(undefined);
      const result = await runOperation({ submit }, poll, {
        affectedKeys,
        onProgress: setOperation,
        onRejected: (): void => {
          requestRef.current.action = undefined;
        },
        timeoutMs,
      });
      setOperation(result.operation);
      if (result.kind === "finished") {
        requestRef.current.action = undefined;
      }
      return finishOperation(result, owner.id, removed);
    },
    onSettled: (): void => {
      requestRef.current.active = false;
    },
    onError: async (error: Error): Promise<void> => {
      if (error instanceof ApiQueryError && requiresReconcile(error.failure)) {
        await Promise.all(
          affectedKeys.map((queryKey) => queryClient.invalidateQueries({ queryKey })),
        );
      }
    },
  });
  const register = (input: PublicationInput): void =>
    submitPublication(requestRef.current, mutation.mutate, {
      key: `register:${input.instanceId}:${input.port}:${input.publicName}`,
      command: (key: string) => publicationActionApi.create(owner.id, input, key),
    });
  const remove = ({ id, instanceId, port, publicName }: PublicEndpointDetail): void =>
    submitPublication(requestRef.current, mutation.mutate, {
      key: `remove:${id}`,
      command: (key: string) => publicationActionApi.remove(id, key),
      removed: { instanceId, port, publicName },
    });
  const undoInput = mutation.data?.undo;
  return {
    ...mutationResult(mutation.error, mutation.data),
    isBusy: mutation.isPending,
    operation,
    register,
    remove,
    undo: undoInput && ((): void => register(undoInput)),
  };
};

export type { PublicationOperations };
export { afterRemove, usePublicationOperations };
