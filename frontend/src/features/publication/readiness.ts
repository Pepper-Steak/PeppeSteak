import type { PartState as ApiPartState } from "../../api/publication.ts";

type PartState = ApiPartState;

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

type StageState = "done" | "now" | "later" | "failed";

const phaseState = (phase: readonly ProgressStep[]): StageState => {
  if (phase.some(({ status }) => status === "failed")) {
    return "failed";
  }
  if (phase.length > 0 && phase.every(({ status }) => status === "succeeded")) {
    return "done";
  }
  if (phase.some(({ status }) => status !== "pending")) {
    return "now";
  }
  return "later";
};

/** 処理の段階がすべて終わった後、公開の経路・名前・証明書が揃ったら「利用可能」になる。 */
const availableState = (areStagesDone: boolean, endpoint: Readiness | undefined): StageState => {
  if (!areStagesDone) {
    return "later";
  }
  if (endpoint === "failed") {
    return "failed";
  }
  if (endpoint === "ready") {
    return "done";
  }
  return "now";
};

type RegistrationStage = (typeof publicationStages)[number]["label"] | "available";
interface RegistrationProgress {
  readonly label: RegistrationStage;
  readonly state: StageState;
}

/**
 * 登録の段階（名前の登録中 → 経路設定中 → 証明書の準備中 → 利用可能）。
 * endpoint は公開の状態（dns・route・tls）から求めた準備の状態で、まだ取得していなければ undefined。
 */
const registrationProgress = (
  steps: readonly ProgressStep[],
  endpoint?: Readiness,
): readonly RegistrationProgress[] => {
  const stages = publicationStages.map(({ label, names }): RegistrationProgress => {
    const stageNames: readonly string[] = names;
    return { label, state: phaseState(steps.filter(({ name }) => stageNames.includes(name))) };
  });
  const areStagesDone = stages.every(({ state }) => state === "done");
  return [...stages, { label: "available", state: availableState(areStagesDone, endpoint) }];
};

export type { PartState, Readiness, RegistrationProgress, RegistrationStage };
export { readiness, registrationProgress };
