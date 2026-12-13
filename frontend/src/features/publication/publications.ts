import { browserApiClient } from "../../api/client.ts";
import type {
  PublicationActionPort as ApiPublicationActionPort,
  PublicationDetails as ApiPublicationDetails,
  PublicationInput as ApiPublicationInput,
  PublicEndpointDetail as ApiPublicEndpointDetail,
  PublicName as ApiPublicName,
} from "../../api/publication.ts";
import { createPublicationActionApi } from "../../api/publication.ts";
import {
  type GenerateIdempotencyKey,
  generateIdempotencyKey,
  type Operation,
  prepareOperationSubmission,
  type SubmitOperation,
} from "../operation/public.ts";
import { publicNameIssue } from "./publicName.ts";
import {
  type Readiness,
  type RegistrationProgress,
  readiness,
  registrationProgress,
} from "./readiness.ts";

type PublicationInput = ApiPublicationInput;

type PublicEndpointDetail = ApiPublicEndpointDetail;

type PublicName = ApiPublicName;

type PublicationDetails = ApiPublicationDetails;

type PublicationActionPort = ApiPublicationActionPort;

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

export const publicationActions = createPublicationActionUseCases(
  createPublicationActionApi(browserApiClient),
  generateIdempotencyKey,
);
