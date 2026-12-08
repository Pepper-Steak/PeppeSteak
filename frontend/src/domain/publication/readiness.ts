type PartState = "pending" | "ready" | "failed";

interface Parts {
  readonly dns: PartState;
  readonly route: PartState;
  readonly tls: PartState;
}

type Readiness = "ready" | "pending" | "failed";

const readiness = ({ dns, route, tls }: Parts): Readiness => {
  if (dns === "ready" && route === "ready" && tls === "ready") {
    return "ready";
  }
  if (dns === "failed" || route === "failed" || tls === "failed") {
    return "failed";
  }
  return "pending";
};

interface ProgressStep {
  readonly name: string;
  readonly status: "pending" | "running" | "succeeded" | "failed";
}

const publicationStages = [
  { label: "name", names: ["allow_port", "create_dns_record"] },
  { label: "route", names: ["apply_route"] },
  { label: "certificate", names: ["await_certificate"] },
] as const;

const phaseState = (phase: readonly ProgressStep[]): "done" | "now" | "later" => {
  if (phase.length > 0 && phase.every(({ status }) => status === "succeeded")) {
    return "done";
  }
  if (phase.some(({ status }) => status !== "pending")) {
    return "now";
  }
  return "later";
};

type RegistrationStage = (typeof publicationStages)[number]["label"];
interface RegistrationProgress {
  readonly label: RegistrationStage;
  readonly state: "done" | "now" | "later";
}

const registrationProgress = (steps: readonly ProgressStep[]): readonly RegistrationProgress[] =>
  publicationStages.map(({ label, names }) => {
    const stageNames: readonly string[] = names;
    return { label, state: phaseState(steps.filter(({ name }) => stageNames.includes(name))) };
  });

export type { PartState, Readiness, RegistrationProgress, RegistrationStage };
export { readiness, registrationProgress };
