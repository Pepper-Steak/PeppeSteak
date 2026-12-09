import type {
  BorrowerInstance,
  BorrowerLending,
  LendingStatus,
} from "../../../application/lending/lenderBorrowers.ts";
import type { StatusPillProps } from "../../ui/StatusPill/StatusPill.tsx";
import type { Row } from "./borrowersProps.ts";

const mibPerGib = 1024;
const statuses: Readonly<Record<LendingStatus, StatusPillProps>> = {
  active: { label: "利用中", tone: "ok" },
  paused: { label: "一時停止中", tone: "warn" },
  terminated: { label: "終了済み", tone: "off" },
  terminating: { label: "終了処理中", tone: "running" },
};
const powerStatus: Readonly<Record<BorrowerInstance["power"], StatusPillProps>> = {
  running: { label: "稼働中", tone: "ok" },
  stopped: { label: "停止中", tone: "off" },
  unknown: { label: "不明", tone: "warn" },
};
const titleFor = (lending: BorrowerLending): string => {
  if (lending.name !== undefined && lending.name.trim().length > 0) {
    return lending.name;
  }
  return "名前を取得できませんでした";
};

const asRow = (lending: BorrowerLending): Row => {
  const { expiresAt, id, limits, status, usage } = lending;
  return {
    deadline: new Date(expiresAt),
    id,
    name: titleFor(lending),
    status: statuses[status],
    usage: {
      cpu: { limit: limits.cpuCores, used: usage.cpuCores },
      disk: { limit: limits.storageGiB, used: usage.storageGiB },
      memory: { limit: limits.memoryMiB / mibPerGib, used: usage.memoryMiB / mibPerGib },
      names: { limit: limits.publicNameCount, used: usage.publicNameCount },
      vms: { limit: limits.instanceCount, used: usage.instanceCount },
    },
  };
};

export { asRow, powerStatus, titleFor };
