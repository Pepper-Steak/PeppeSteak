// biome-ignore-all lint/security/noSecrets: Japanese display copy is not a credential.
import { type QueryKey, useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import type { ApiFailure } from "../../application/api/ApiResult.ts";
import type { BorrowerOwner } from "../../application/identity/ownerSelection.ts";
import type { Operation, SubmitOperation } from "../../application/operation/operation.ts";
import type {
  PublicationActionUseCases,
  PublicationInput,
  PublicEndpointDetail,
} from "../../application/publication/publications.ts";
import { inspectReadiness } from "../../application/publication/publications.ts";
import { ApiQueryError, apiFailureMessage, unwrapApiResult } from "../api/apiErrors.ts";
import { useOperationPolling } from "../query/useOperationPolling.ts";
import type { PublicationNotice } from "./publicationProps.ts";
import { failureNotice } from "./publicationViewState.ts";

const notFound = 404;
const intervalMs = 1500;
const timeoutMs = 300_000;

interface PublicationAction {
  readonly submit: SubmitOperation;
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

const afterCreate = async (
  publication: PublicationActionUseCases,
  id: string,
): Promise<SubmissionResult> => {
  const result = await publication.get(id);
  if (result.kind === "success" && inspectReadiness(result.data) === "ready") {
    return { notice: { kind: "success", title: "公開サービスが利用可能になりました。" } };
  }
  if (result.kind === "success" && inspectReadiness(result.data) === "failed") {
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
  publication: PublicationActionUseCases,
  borrowerId: string,
  removed: PublicationInput,
): Promise<SubmissionResult> => {
  const result = await publication.names(borrowerId);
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
  publication: PublicationActionUseCases,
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
    return afterRemove(publication, ownerId, removed);
  }
  return afterCreate(publication, result.operation.target.id);
};

const requiresReconcile = (failure: ApiFailure): boolean =>
  failure.kind !== "network" && failure.status === notFound;

const mutationFailureMessage = (failure: ApiFailure): string => {
  if (requiresReconcile(failure)) {
    return "対象が見つかりません。最新の一覧を確認してください。";
  }
  return apiFailureMessage(failure);
};

const mutationResult = (
  mutation: {
    readonly error: Error | null;
    readonly data: SubmissionResult | undefined;
    readonly isPending: boolean;
  },
  operation: Operation | undefined,
  register: PublicationOperations["register"],
  remove: PublicationOperations["remove"],
): PublicationOperations => {
  if (mutation.error instanceof ApiQueryError) {
    return {
      error: mutation.error.failure,
      isBusy: false,
      notice: { kind: "error", title: mutationFailureMessage(mutation.error.failure) },
      operation,
      register,
      remove,
      undo: undefined,
    };
  }
  const undoInput = mutation.data?.undo;
  return {
    error: undefined,
    isBusy: mutation.isPending,
    notice: mutation.data?.notice,
    operation,
    register,
    remove,
    undo: undoInput && ((): void => register(undoInput)),
  };
};

const usePublicationOperations = (
  owner: BorrowerOwner,
  publication: PublicationActionUseCases,
  affectedKeys: readonly QueryKey[],
): PublicationOperations => {
  const poll = useOperationPolling();
  const queryClient = useQueryClient();
  const [operation, setOperation] = useState<Operation | undefined>();
  const mutation = useMutation({
    mutationFn: async ({ submit, removed }: PublicationAction): Promise<SubmissionResult> => {
      setOperation(undefined);
      const accepted = unwrapApiResult(await submit());
      setOperation(accepted);
      const result = await poll(
        accepted,
        { intervalMs, onProgress: setOperation, timeoutMs },
        affectedKeys,
      );
      setOperation(result.operation);
      return finishOperation(result, publication, owner.id, removed);
    },
    onError: async (error: Error): Promise<void> => {
      if (error instanceof ApiQueryError && requiresReconcile(error.failure)) {
        await Promise.all(
          affectedKeys.map((queryKey) => queryClient.invalidateQueries({ queryKey })),
        );
      }
    },
  });
  const register = (input: PublicationInput): void => {
    mutation.mutate({ submit: publication.prepareCreate(owner.id, input) });
  };
  const remove = ({ id, instanceId, port, publicName }: PublicEndpointDetail): void => {
    mutation.mutate({
      removed: { instanceId, port, publicName },
      submit: publication.prepareRemove(id),
    });
  };
  return mutationResult(mutation, operation, register, remove);
};

export type { PublicationOperations };
export { afterRemove, usePublicationOperations };
