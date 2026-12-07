import { type QueryKey, type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { useLocation } from "react-router";
import type { BorrowerOwner } from "../../../application/identity/ownerSelection.ts";
import type { CurrentUser } from "../../../application/identity/session.ts";
import type { SshKey } from "../../../application/identity/sshKeys.ts";
import type { ComputeInstance } from "../../../domain/compute/instance.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { useConsoleScope } from "../../app/consoleScope.ts";
import { useMe } from "../../identity/useMe.ts";
import { ownerQueryKey } from "../../query/queryKeys.ts";
import { BorrowerStartPresentational } from "./BorrowerStartPresentational.tsx";

const noUserKeysKey: QueryKey = ["identity", "no-user", "ssh-keys"];
const noOwnerInstancesKey: QueryKey = ["compute", "no-owner", "instances"];

const getOwnerId = (owner: BorrowerOwner | undefined): string => {
  if (owner === undefined) {
    throw new Error("表示できる持ち主がありません。");
  }
  return owner.id;
};

const keysQueryKey = (userId: string | undefined): QueryKey => {
  if (userId === undefined) {
    return noUserKeysKey;
  }
  return ownerQueryKey("identity", { id: userId, kind: "user" }, "ssh-keys");
};

const instancesQueryKey = (owner: BorrowerOwner | undefined): QueryKey => {
  if (owner === undefined) {
    return noOwnerInstancesKey;
  }
  return ownerQueryKey("compute", owner, "instances");
};

interface StartReads {
  readonly keys: UseQueryResult<readonly SshKey[], Error>;
  readonly instances: UseQueryResult<readonly ComputeInstance[], Error>;
}

const useStartReads = (
  owner: BorrowerOwner | undefined,
  userId: string | undefined,
): StartReads => {
  const { compute, sshKeys } = useApiUseCases();
  const keys = useQuery<readonly SshKey[]>({
    enabled: userId !== undefined,
    queryFn: async (): Promise<readonly SshKey[]> => unwrapApiResult(await sshKeys.list()),
    queryKey: keysQueryKey(userId),
  });
  const instances = useQuery<readonly ComputeInstance[]>({
    enabled: owner !== undefined,
    queryFn: async (): Promise<readonly ComputeInstance[]> =>
      unwrapApiResult(await compute.listInstances(getOwnerId(owner))),
    queryKey: instancesQueryKey(owner),
  });
  return { instances, keys };
};

const retryReads = async (
  me: UseQueryResult<CurrentUser, Error>,
  reads: StartReads,
): Promise<void> => {
  await Promise.all([me.refetch(), reads.keys.refetch(), reads.instances.refetch()]);
};

const entryKind = (state: unknown): "invite" | "login" => {
  if (typeof state === "object" && state !== null && "from" in state && state.from === "invite") {
    return "invite";
  }
  return "login";
};

interface StartRenderState {
  readonly owner: BorrowerOwner | undefined;
  readonly ownerLabel: string | undefined;
  readonly me: UseQueryResult<CurrentUser, Error>;
  readonly reads: StartReads;
  readonly routeState: unknown;
  readonly onRetry: () => Promise<void>;
}

const renderStart = ({
  owner,
  ownerLabel,
  me,
  reads,
  routeState,
  onRetry,
}: StartRenderState): ReactElement => {
  if (owner === undefined) {
    return <BorrowerStartPresentational ownerLabel={ownerLabel} state="no-owner" />;
  }
  if (me.isError || reads.keys.isError || reads.instances.isError) {
    return (
      <BorrowerStartPresentational
        message="利用開始の準備状況を取得できませんでした。"
        onRetry={onRetry}
        ownerLabel={ownerLabel}
        state="error"
      />
    );
  }
  if (
    me.data === undefined ||
    reads.keys.data === undefined ||
    reads.instances.data === undefined
  ) {
    return <BorrowerStartPresentational ownerLabel={ownerLabel} state="loading" />;
  }
  return (
    <BorrowerStartPresentational
      from={entryKind(routeState)}
      hasInstance={reads.instances.data.length > 0}
      hasKeys={reads.keys.data.length > 0}
      ownerLabel={ownerLabel}
      state="ready"
    />
  );
};

export const BorrowerStartContainer = (): ReactElement => {
  const { owner, ownerLabel } = useConsoleScope();
  const me = useMe();
  const reads = useStartReads(owner, me.data?.id);
  const location = useLocation();
  const onRetry = async (): Promise<void> => retryReads(me, reads);
  return renderStart({
    me,
    onRetry,
    owner,
    ownerLabel,
    reads,
    routeState: location.state,
  });
};
