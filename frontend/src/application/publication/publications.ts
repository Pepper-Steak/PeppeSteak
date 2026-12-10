import { publicNameIssue } from "../../domain/publication/publicName.ts";
import {
  type PartState,
  type Readiness,
  type RegistrationProgress,
  readiness,
  registrationProgress,
} from "../../domain/publication/readiness.ts";

import type { ApiResult } from "../api/ApiResult.ts";
import {
  type GenerateIdempotencyKey,
  type Operation,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/operation.ts";

interface PublicationInput {
  readonly publicName: string;
  readonly instanceId: string;
  readonly port: number;
}

interface PublicEndpointDetail extends PublicationInput {
  readonly id: string;
  readonly dns: PartState;
  readonly route: PartState;
  readonly tls: PartState;
}

interface PublicName {
  readonly name: string;
  readonly status: "held" | "in_use";
}

interface PublicationDetails {
  readonly names: (borrower: string) => Promise<ApiResult<readonly PublicName[]>>;
  readonly get: (id: string) => Promise<ApiResult<PublicEndpointDetail>>;
}

interface PublicationActionPort extends PublicationDetails {
  readonly create: (
    borrower: string,
    input: PublicationInput,
    key: string,
  ) => Promise<ApiResult<Operation>>;
  readonly remove: (id: string, key: string) => Promise<ApiResult<Operation>>;
}

interface PublicationActionUseCases extends PublicationDetails {
  readonly prepareCreate: (borrower: string, input: PublicationInput) => SubmitOperation;
  readonly prepareRemove: (id: string) => SubmitOperation;
}

const createPublicationActionUseCases = (
  { names, get, create, remove }: PublicationActionPort,
  generateKey: GenerateIdempotencyKey,
): PublicationActionUseCases => ({
  get,
  names,
  prepareCreate: (borrower: string, input: PublicationInput): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => create(borrower, input, key)),
  prepareRemove: (id: string): SubmitOperation =>
    prepareOperationSubmission(generateKey, (key) => remove(id, key)),
});

const inspectReadiness = (endpoint: PublicEndpointDetail): Readiness => readiness(endpoint);

const endpointReadiness = (endpoint: PublicEndpointDetail | undefined): Readiness | undefined => {
  if (endpoint === undefined) {
    return undefined;
  }
  return readiness(endpoint);
};

const inspectProgress = (
  steps: Operation["steps"],
  endpoint?: PublicEndpointDetail,
): readonly RegistrationProgress[] => registrationProgress(steps, endpointReadiness(endpoint));

const checkPublicName = (
  value: string,
  reservedNames?: ReadonlySet<string>,
): ReturnType<typeof publicNameIssue> => publicNameIssue(value, reservedNames);

export type {
  PublicationActionPort,
  PublicationActionUseCases,
  PublicationInput,
  PublicEndpointDetail,
  PublicName,
};

export { checkPublicName, createPublicationActionUseCases, inspectProgress, inspectReadiness };
