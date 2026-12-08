import type {
  BorrowerLending,
  LendingStatus,
} from "../../../application/lending/lenderBorrowers.ts";
import type { Row } from "./borrowersProps.ts";

const statuses: Record<LendingStatus, string> = {
  active: "利用中",
  paused: "一時停止中",
  terminated: "終了済み",
  terminating: "終了処理中",
};
const titleFor = (lending: BorrowerLending): string => {
  if (lending.name !== undefined && lending.name.trim().length > 0) {
    return lending.name;
  }
  let kind = "個人";
  if (lending.borrowerKind === "organization") {
    kind = "組織";
  }
  return `${kind} ${lending.borrowerId}`;
};

const asRow = (lending: BorrowerLending): Row => ({
  deadline: lending.expiresAt,
  id: lending.id,
  name: titleFor(lending),
  status: statuses[lending.status],
  usage: `VM ${lending.usage.instanceCount}/${lending.limits.instanceCount} 台 / CPU ${lending.usage.cpuCores}/${lending.limits.cpuCores} / メモリ ${lending.usage.memoryMiB}/${lending.limits.memoryMiB} MiB / ディスク ${lending.usage.storageGiB}/${lending.limits.storageGiB} GiB / 公開名 ${lending.usage.publicNameCount}/${lending.limits.publicNameCount}`,
});

export { asRow, titleFor };
