import { describe, expect, it } from "vitest";
import { readiness, registrationProgress } from "../features/publication/readiness.ts";

describe("publication readiness", () => {
  it("requires verified DNS, route and TLS", () => {
    expect(readiness({ dns: "ready", route: "ready", tls: "pending" })).toBe("pending");
    expect(readiness({ dns: "ready", route: "ready", tls: "ready" })).toBe("ready");
    expect(readiness({ dns: "failed", route: "ready", tls: "pending" })).toBe("failed");
  });

  it("keeps completed and interrupted stages distinct", () => {
    const steps = registrationProgress([
      { name: "allow_port", status: "succeeded" },
      { name: "create_dns_record", status: "succeeded" },
      { name: "apply_route", status: "failed" },
      { name: "await_certificate", status: "pending" },
    ]);
    expect(steps.map(({ state }) => state)).toStrictEqual(["done", "failed", "later", "later"]);
  });

  const finished = [
    { name: "allow_port", status: "succeeded" },
    { name: "create_dns_record", status: "succeeded" },
    { name: "apply_route", status: "succeeded" },
    { name: "await_certificate", status: "succeeded" },
  ] as const;

  it("shows the available stage only after the endpoint is ready", () => {
    const available = (endpoint?: "ready" | "pending" | "failed"): string | undefined =>
      registrationProgress(finished, endpoint).at(-1)?.state;
    expect(registrationProgress(finished).map(({ label }) => label)).toStrictEqual([
      "name",
      "route",
      "certificate",
      "available",
    ]);
    expect(available()).toBe("now");
    expect(available("pending")).toBe("now");
    expect(available("ready")).toBe("done");
    expect(available("failed")).toBe("failed");
  });
});
