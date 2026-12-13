import type { QueryOwner as _QueryOwner } from "../../api/queryKeys.ts";
import {
  itemQueryKey as _itemQueryKey,
  ownerQueryKey as _ownerQueryKey,
} from "../../api/queryKeys.ts";
import type { ActionNotice as _LenderAction } from "./actionPriority.ts";
import { rankActions as _prioritizeActions } from "./actionPriority.ts";
import { generateIdempotencyKey as browserIdempotencyKey } from "./browserOperationPorts.ts";
import type {
  HistoryLending as _HistoryLending,
  HistoryResourceKind as _HistoryResourceKind,
  NamedHistoryResource as _NamedHistoryResource,
  OperationFilters as _OperationFilters,
  OperationKind as _OperationKind,
} from "./history.ts";
import { operationHistory as importedOperationHistory } from "./history.ts";
import type {
  GenerateIdempotencyKey as _GenerateIdempotencyKey,
  Operation as _Operation,
  OperationStatus as _OperationStatus,
  SubmitOperation as _SubmitOperation,
} from "./operation.ts";
import {
  canRetryOperation as _canRetryOperation,
  prepareOperationSubmission as _prepareOperationSubmission,
} from "./operation.ts";
import { operations as importedOperations } from "./operationReads.ts";
import type {
  PollingResult as _PollingResult,
  PollOperation as _PollOperation,
} from "./pollOperation.ts";
import { pollOperation as importedPollOperation } from "./pollOperation.ts";
import { useOperationPolling as _useOperationPolling } from "./useOperationPolling.ts";

export type HistoryLending = _HistoryLending;
export type HistoryResourceKind = _HistoryResourceKind;
export type NamedHistoryResource = _NamedHistoryResource;
export type OperationFilters = _OperationFilters;
export type OperationKind = _OperationKind;
export type LenderAction = _LenderAction;
export type GenerateIdempotencyKey = _GenerateIdempotencyKey;
export type Operation = _Operation;
export type OperationStatus = _OperationStatus;
export type SubmitOperation = _SubmitOperation;
export type PollingResult = _PollingResult;
export type QueryOwner = _QueryOwner;
export const prioritizeActions: typeof _prioritizeActions = _prioritizeActions;
export const canRetryOperation: typeof _canRetryOperation = _canRetryOperation;
export const prepareOperationSubmission: typeof _prepareOperationSubmission =
  _prepareOperationSubmission;
export const itemQueryKey: typeof _itemQueryKey = _itemQueryKey;
export const ownerQueryKey: typeof _ownerQueryKey = _ownerQueryKey;
export const useOperationPolling: typeof _useOperationPolling = _useOperationPolling;

export type PollOperation = _PollOperation;

export const pollOperation: typeof importedPollOperation = importedPollOperation;

export const operations: typeof importedOperations = importedOperations;

export const operationHistory: typeof importedOperationHistory = importedOperationHistory;

export const generateIdempotencyKey: typeof browserIdempotencyKey = browserIdempotencyKey;

export type OperationReads = typeof operations;
