import type { ComputeHost } from "../application/compute/hostAdmin.ts";
import type { StatusPillProps } from "./ui/StatusPill/StatusPill.tsx";

const hostStatusPresentation: Readonly<Record<ComputeHost["status"], StatusPillProps>> = {
  maintenance: { label: "保守中", tone: "warn" },
  online: { label: "正常", tone: "ok" },
  unreachable: { label: "接続できません", tone: "error" },
};

export { hostStatusPresentation };
