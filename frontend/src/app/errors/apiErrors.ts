import { ApiQueryError } from "../../api/apiErrors.ts";

const firstClientErrorStatus = 400;
const firstServerErrorStatus = 500;

export const isDefinitiveApiRejection = (error: unknown): boolean => {
  if (!(error instanceof ApiQueryError) || error.failure.kind === "network") {
    return false;
  }
  const { status } = error.failure;
  return (
    status !== undefined && status >= firstClientErrorStatus && status < firstServerErrorStatus
  );
};
