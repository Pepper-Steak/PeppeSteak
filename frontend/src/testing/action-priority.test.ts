import { describe, expect, it } from "vitest";
import { type ActionNotice, rankActions } from "../features/operation/actionPriority.ts";

const sample = (id: string, reason: ActionNotice["reason"], detectedAt: string): ActionNotice => ({
  detectedAt,
  id,
  reason,
  summary: id,
  target: id,
});

describe("action ranking", () => {
  it("prioritizes abnormal and recent items", () => {
    const recent = "2026-12-02T00:00:00Z";
    const earlier = "2026-12-01T00:00:00Z";
    const notices = [
      sample("warning", "github_org_link_lost", recent),
      sample("old", "compute_host_unreachable", earlier),
      sample("new", "compute_host_unreachable", recent),
    ];
    expect(
      rankActions(notices).map(({ area, id, isAbnormal }) => [id, area, isAbnormal]),
    ).toStrictEqual([
      ["new", "hosts", true],
      ["old", "hosts", true],
      ["warning", "organizations", false],
    ]);
  });

  it("does not modify the given notices", () => {
    const notice = sample("host", "compute_host_unreachable", "2026-12-01T00:00:00Z");
    const [ranked] = rankActions([notice]);
    expect(ranked?.isAbnormal).toBe(true);
    expect(notice).toStrictEqual(
      sample("host", "compute_host_unreachable", "2026-12-01T00:00:00Z"),
    );
  });
});
