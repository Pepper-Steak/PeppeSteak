import { type QueryKey, useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { useNavigate } from "react-router";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { SubmitOperation } from "../../../application/operation/operation.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useOperationPolling } from "../../query/useOperationPolling.ts";
import type { InstanceDetailActions } from "./instanceDetailActionHandlers.ts";
import {
  type ActionKind,
  type ActionState,
  createActionHandlers,
} from "./instanceDetailActionHandlers.ts";

interface UseDetailActionsOptions {
  readonly owner: BorrowerOwner | undefined;
  readonly instanceId: string;
  readonly instanceKey: QueryKey;
  readonly onDeleteStarted: () => void;
  readonly onDeleteFailed: () => void;
}

interface KeyLookupBusyState {
  readonly keyLookupBusy: boolean;
  readonly canBeginKeyLookupUpdate: () => boolean;
  readonly finishKeyLookupUpdate: () => void;
}

const useKeyLookupBusy = (): KeyLookupBusyState => {
  const [keyLookupBusy, setKeyLookupBusy] = useState<boolean>(false);
  const isBusyRef = useRef<boolean>(false);
  const canBeginKeyLookupUpdate = (): boolean => {
    if (isBusyRef.current) {
      return false;
    }
    isBusyRef.current = true;
    setKeyLookupBusy(true);
    return true;
  };
  const finishKeyLookupUpdate = (): void => {
    isBusyRef.current = false;
    setKeyLookupBusy(false);
  };
  return { canBeginKeyLookupUpdate, finishKeyLookupUpdate, keyLookupBusy };
};

const useActionState = (): ActionState => {
  const [busy, setIsBusy] = useState<boolean>(false);
  const busyRef = useRef<boolean>(false);
  const setBusy = (isBusyValue: boolean): void => {
    busyRef.current = isBusyValue;
    setIsBusy(isBusyValue);
  };
  const [confirmingDelete, setConfirmingDelete] = useState<boolean>(false);
  const [actionError, setActionError] = useState<string | undefined>(undefined);
  const [stopped, setStopped] = useState<boolean>(false);
  const submissionCommandsRef = useRef<Map<ActionKind, SubmitOperation>>(new Map());
  const keyLookupBusy = useKeyLookupBusy();
  return {
    actionError,
    busy,
    busyRef,
    confirmingDelete,
    setActionError,
    setBusy,
    setConfirmingDelete,
    ...keyLookupBusy,
    setStopped,
    submissionCommandsRef,
    stopped,
  };
};

const useInstanceDetailActions = (options: UseDetailActionsOptions): InstanceDetailActions => {
  const { compute } = useApiUseCases();
  const poll = useOperationPolling();
  const client = useQueryClient();
  const navigate = useNavigate();
  const state = useActionState();
  return createActionHandlers({ ...options, client, compute, navigate, poll, state });
};

export type { InstanceDetailActions } from "./instanceDetailActionHandlers.ts";
export { useInstanceDetailActions };
