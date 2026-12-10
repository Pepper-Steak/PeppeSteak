import { describe, expect, it } from "vitest";
import { readiness, registrationProgress } from "../domain/publication/readiness.ts";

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
    expect(steps.map(({ state }) => state)).toStrictEqual(["done", "now", "later"]);
  });
});
