// biome-ignore-all lint/security/noSecrets: 合成の VM 操作データを使う。
import { QueryClient, type QueryKey } from "@tanstack/react-query";
import type { NavigateFunction } from "react-router";
import type { ApiResult } from "../application/api/ApiResult.ts";
import {
  type ComputePort,
  type ComputeUseCases,
  createComputeUseCases,
  type InstanceConnection,
  type InstanceSize,
  type InstanceTemplate,
} from "../application/compute/instances.ts";
import type { BorrowerOwner } from "../application/identity/ownerSelection.ts";
import type { Operation, SubmitOperation } from "../application/operation/operation.ts";
import type { PollingResult } from "../application/operation/pollOperation.ts";
import type { ComputeInstance } from "../domain/compute/instance.ts";
import type {
  ActionKind,
  ActionState,
} from "../presentation/compute/detail/instanceDetailActionHandlers.ts";
import { createActionHandlers } from "../presentation/compute/detail/instanceDetailActionHandlers.ts";
import type { useOperationPolling } from "../presentation/query/useOperationPolling.ts";

const owner: BorrowerOwner = {
  displayName: "Alice",
  id: "alice",
  kind: "user",
  organizationAdmin: false,
};
const runningOperation: Operation = {
  borrower: { id: owner.id, kind: "user" },
  createdAt: "2026-12-07T00:00:00.000Z",
  failure: undefined,
  id: "operation-1",
  kind: "start_instance",
  lendingId: "lending-1",
  requestedBy: owner.id,
  status: "running",
  steps: [],
  target: { id: "vm-1", type: "instance" },
  updatedAt: "2026-12-07T00:00:00.000Z",
};
const succeededOperation: Operation = { ...runningOperation, status: "succeeded" };
const successResult = <Data>(data: Data): ApiResult<Data> => ({ data, kind: "success" });

interface MutableState {
  readonly action: ActionState;
  readonly setDeleting: (deleting: boolean) => void;
  readonly get: () => MutableStateSnapshot;
}

interface MutableStateSnapshot {
  readonly busy: boolean;
  readonly deleting: boolean;
  readonly stopped: boolean;
  readonly error: string | undefined;
}

interface MutableValues {
  busy: boolean;
  confirmingDelete: boolean;
  actionError: string | undefined;
  stopped: boolean;
  keyLookupBusy: boolean;
  deleting: boolean;
}

const mutableState = (): MutableState => {
  const values: MutableValues = {
    actionError: undefined,
    busy: false,
    confirmingDelete: false,
    deleting: false,
    keyLookupBusy: false,
    stopped: false,
  };
  const busyRef = { current: false };
  const submissionCommandsRef = { current: new Map<ActionKind, SubmitOperation>() };
  const action: ActionState = {
    get actionError(): string | undefined {
      return values.actionError;
    },
    get busy(): boolean {
      return values.busy;
    },
    busyRef,
    get confirmingDelete(): boolean {
      return values.confirmingDelete;
    },
    get stopped(): boolean {
      return values.stopped;
    },
    get keyLookupBusy(): boolean {
      return values.keyLookupBusy;
    },
    canBeginKeyLookupUpdate: (): boolean => {
      if (values.keyLookupBusy) {
        return false;
      }
      values.keyLookupBusy = true;
      return true;
    },
    finishKeyLookupUpdate: (): void => {
      values.keyLookupBusy = false;
    },
    setActionError: (errorMessage: string | undefined): void => {
      values.actionError = errorMessage;
    },
    setBusy: (isBusyValue: boolean): void => {
      values.busy = isBusyValue;
      busyRef.current = isBusyValue;
    },
    setConfirmingDelete: (isConfirmingDeleteValue: boolean): void => {
      values.confirmingDelete = isConfirmingDeleteValue;
    },
    setStopped: (didStop: boolean): void => {
      values.stopped = didStop;
    },
    submissionCommandsRef,
  };
  const getState = (): MutableStateSnapshot => ({
    busy: values.busy,
    deleting: values.deleting,
    error: values.actionError,
    stopped: values.stopped,
  });
  return {
    action,
    get: getState,
    setDeleting: (isDeleting: boolean): void => {
      values.deleting = isDeleting;
    },
  };
};

type PollingRun = ReturnType<typeof useOperationPolling>;
type PollingArguments = Parameters<PollingRun>;

const createHandlers = (
  compute: ComputeUseCases,
  poll: PollingRun,
  state: MutableState,
): ReturnType<typeof createActionHandlers> => {
  const navigate: NavigateFunction = (): void => undefined;
  return createActionHandlers({
    client: new QueryClient(),
    compute,
    instanceId: "vm-1",
    instanceKey: ["compute", "instances", owner.id, "vm-1"] satisfies QueryKey,
    navigate,
    onDeleteFailed: (): void => state.setDeleting(false),
    onDeleteStarted: (): void => state.setDeleting(true),
    owner,
    poll,
    state: state.action,
  });
};

const instanceFixture: ComputeInstance = {
  activeOperationId: undefined,
  borrowerId: owner.id,
  createdAt: "2026-12-07T00:00:00.000Z",
  desiredState: "running",
  id: "vm-1",
  ipAddress: "192.0.2.10",
  keyLookupEnabled: true,
  lendingId: "lending-1",
  lifecycle: "ready",
  name: "web-server",
  observedAt: "2026-12-07T00:00:00.000Z",
  observedState: "running",
  sizeId: "small",
  templateId: "linux",
};
const connectionFixture: InstanceConnection = {
  bastionHost: "bastion.example.test",
  bastionHostKeyFingerprint: "SHA256:bastion",
  bastionPort: 2222,
  bastionUser: "alice",
  instanceAddress: "192.0.2.10",
  instanceHostKeyFingerprint: "SHA256:vm",
  instanceUser: "ubuntu",
  status: "ready",
};
const templateFixture: InstanceTemplate = { id: "linux", name: "Linux" };
const sizeFixture: InstanceSize = {
  cpuCores: 2,
  id: "small",
  memoryMiB: 2048,
  name: "Small",
  storageGiB: 20,
};

const createPort = (
  sentKeys: string[],
  stopResponses: ApiResult<Operation>[] = [],
  deleteResponses: ApiResult<Operation>[] = [],
): ComputePort => ({
  createInstance: (): Promise<ApiResult<Operation>> =>
    Promise.resolve(successResult(runningOperation)),
  deleteInstance: (): Promise<ApiResult<Operation>> =>
    Promise.resolve(deleteResponses.shift() ?? successResult(runningOperation)),
  getConnection: (): Promise<ApiResult<InstanceConnection>> =>
    Promise.resolve(successResult(connectionFixture)),
  getInstance: (): Promise<ApiResult<ComputeInstance>> =>
    Promise.resolve(successResult(instanceFixture)),
  listInstances: (): Promise<ApiResult<readonly ComputeInstance[]>> =>
    Promise.resolve(successResult([])),
  listSizes: (): Promise<ApiResult<readonly InstanceSize[]>> =>
    Promise.resolve(successResult([sizeFixture])),
  listTemplates: (): Promise<ApiResult<readonly InstanceTemplate[]>> =>
    Promise.resolve(successResult([templateFixture])),
  startInstance: (_instanceId: string, key: string): Promise<ApiResult<Operation>> => {
    sentKeys.push(key);
    return Promise.resolve(successResult(runningOperation));
  },
  stopInstance: (_instanceId: string, key: string): Promise<ApiResult<Operation>> => {
    sentKeys.push(key);
    return Promise.resolve(stopResponses.shift() ?? successResult(runningOperation));
  },
  updateKeyLookup: (): Promise<ApiResult<ComputeInstance>> =>
    Promise.resolve(successResult(instanceFixture)),
});

const makePoller = (results: PollingResult[]): PollingRun => {
  const poll: PollingRun = (
    _operation: PollingArguments[0],
    _options: PollingArguments[1],
    _affectedKeys: PollingArguments[2],
  ): Promise<PollingResult> => {
    const result = results.shift();
    if (result === undefined) {
      return Promise.reject(new Error("No polling result was prepared."));
    }
    return Promise.resolve(result);
  };
  return poll;
};

const readyResult = (operation = succeededOperation): PollingResult => ({
  kind: "finished",
  operation,
});

interface ActionScenario {
  readonly handlers: ReturnType<typeof createActionHandlers>;
  readonly state: MutableState;
  readonly sentKeys: string[];
  readonly nextKey: () => number;
}

const createActionScenario = (
  poll: PollingRun,
  stopResponses: ApiResult<Operation>[] = [],
  deleteResponses: ApiResult<Operation>[] = [],
): ActionScenario => {
  let nextKey = 0;
  const sentKeys: string[] = [];
  const compute = createComputeUseCases(createPort(sentKeys, stopResponses, deleteResponses), (): string => {
    nextKey += 1;
    return `request-${String(nextKey)}`;
  });
  const state = mutableState();
  const handlers = createHandlers(compute, poll, state);
  return { handlers, nextKey: () => nextKey, sentKeys, state };
};

interface DeferredActionScenario extends ActionScenario {
  readonly pollStarted: Promise<void>;
  readonly releasePoll: (result: PollingResult) => void;
}
const createDeferredActionScenario = (): DeferredActionScenario => {
  let releasePoll: (result: PollingResult) => void = () => undefined;
  let signalPollStarted: () => void = () => undefined;
  const pollStarted = new Promise<void>((resolve) => {
    signalPollStarted = resolve;
  });
  const poll: PollingRun = (
    _operation: PollingArguments[0],
    _options: PollingArguments[1],
    _affectedKeys: PollingArguments[2],
  ): Promise<PollingResult> => {
    signalPollStarted();
    return new Promise<PollingResult>((resolve) => {
      releasePoll = resolve;
    });
  };
  return {
    ...createActionScenario(poll),
    pollStarted,
    releasePoll: (result: PollingResult): void => releasePoll(result),
  };
};

export type { ActionScenario, PollingArguments, PollingRun };
export {
  createActionScenario,
  createDeferredActionScenario,
  makePoller,
  readyResult,
  runningOperation,
};
