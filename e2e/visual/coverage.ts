import type { Scenario } from "./scenarios.ts";

export const hasScenarioCoverage = (scenario: Scenario, used: ReadonlySet<string>): boolean => {
  const expected = new Set([
    ...Object.keys(scenario.overrides),
    ...(scenario.expectedOperations ?? []),
  ]);
  return [...expected].every((operation) => used.has(operation));
};
