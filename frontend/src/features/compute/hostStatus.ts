import type { StatusPillProps } from "../../components/ui/StatusPill/StatusPill.tsx";
import type { ComputeHost } from "./hostAdmin.ts";

const hostStatusPresentation: Readonly<Record<ComputeHost["status"], StatusPillProps>> = {
  maintenance: { label: "保守中", tone: "warn" },
  online: { label: "正常", tone: "ok" },
  unreachable: { label: "接続できません", tone: "error" },
};

export { hostStatusPresentation };
