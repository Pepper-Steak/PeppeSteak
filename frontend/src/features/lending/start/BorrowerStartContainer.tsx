import { type UseQueryResult, useQuery } from "@tanstack/react-query";
import type { ReactElement } from "react";
import { useLocation } from "react-router";
import { instancesOptions } from "../../../api/compute.ts";
import { sshKeysOptions } from "../../../api/identity.ts";
import { ApiReadFeedback } from "../../../shell/errors/ApiReadFeedback.tsx";
import { useOwnedConsoleScope } from "../../../shell/layouts/consoleScope.ts";
import type { ComputeInstance } from "../../compute/public.ts";
import type { CurrentUser, SshKey } from "../../identity/public.ts";
import { type BorrowerOwner, useMe } from "../../identity/public.ts";
import { BorrowerStartPresentational } from "./BorrowerStartPresentational.tsx";

interface StartReads {
  readonly keys: UseQueryResult<readonly SshKey[], Error>;
  readonly instances: UseQueryResult<readonly ComputeInstance[], Error>;
}

const useStartReads = (owner: BorrowerOwner, userId: string | undefined): StartReads => {
  const keys = useQuery<readonly SshKey[]>({
    ...sshKeysOptions(userId),
    enabled: userId !== undefined,
  });
  const instances = useQuery<readonly ComputeInstance[]>({
    ...instancesOptions(owner),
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
  readonly ownerLabel: string | undefined;
  readonly me: UseQueryResult<CurrentUser, Error>;
  readonly reads: StartReads;
  readonly routeState: unknown;
  readonly onRetry: () => Promise<void>;
}

const renderStart = ({
  ownerLabel,
  me,
  reads,
  routeState,
  onRetry,
}: StartRenderState): ReactElement => {
  if (me.isError || reads.keys.isError || reads.instances.isError) {
    return (
      <BorrowerStartPresentational
        feedback={
          <ApiReadFeedback
            errors={[me.error, reads.keys.error, reads.instances.error]}
            title="利用開始の準備状況を取得できませんでした。"
            onRetry={onRetry}
          />
        }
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
  const { owner, ownerLabel } = useOwnedConsoleScope();
  const me = useMe();
  const reads = useStartReads(owner, me.data?.id);
  const location = useLocation();
  const onRetry = async (): Promise<void> => retryReads(me, reads);
  return renderStart({
    me,
    onRetry,
    ownerLabel,
    reads,
    routeState: location.state,
  });
};
