import { useQuery } from "@tanstack/react-query";
import { type ReactElement, useState } from "react";
import type { ApiFailure } from "../../../application/api/ApiResult.ts";
import type {
  BorrowerInstance,
  BorrowerLending,
} from "../../../application/lending/lenderBorrowers.ts";
import { ApiErrorRedirect } from "../../api/ApiErrorRedirect.tsx";
import { apiErrorRoute } from "../../api/apiErrorRoute.ts";
import { unwrapApiResult } from "../../api/apiErrors.ts";
import { ApiReadFeedback } from "../../app/ApiReadFeedback.tsx";
import { useApiUseCases } from "../../app/apiUseCasesContext.ts";
import { Button, ButtonLink } from "../../ui/Button/Button.tsx";
import { ConfirmPanel } from "../../ui/ConfirmPanel/ConfirmPanel.tsx";
import { Notice } from "../../ui/Notice/Notice.tsx";
import { Row, Stack } from "../../ui/Stack/Stack.tsx";
import { BorrowerInstancesPresentational } from "./BorrowerInstancesPresentational.tsx";
import { BorrowerTermsContainer } from "./BorrowerTermsContainer.tsx";
import { detailKey, instancesKey } from "./borrowersKeys.ts";
import { powerStatus } from "./borrowersProjection.ts";
import { useBorrowerActions } from "./useBorrowerActions.ts";

const endText = "貸出を終了";
const pauseText = "貸出を一時停止";
const resumeText = "貸出を再開";
const retryText = "再試行";
const checkText = "進み具合を確認";

const diskDeletion = ({ name, configuredDiskGiB }: BorrowerInstance): string => {
  const consequence = "このデータは元に戻せません。";
  if (configuredDiskGiB === undefined) {
    return `${name} のディスクデータ（容量不明）。${consequence}`;
  }
  return `ディスク ${configuredDiskGiB} GiB（VM ${name} のデータ、構成サイズ）。${consequence}`;
};

const redirectFailure = (failure: ApiFailure | undefined): ReactElement | undefined => {
  if (failure !== undefined && apiErrorRoute(failure, "/") !== undefined) {
    return <ApiErrorRedirect failure={failure} />;
  }
  return undefined;
};

interface ControlsProps {
  readonly lending: BorrowerLending;
  readonly instances: readonly BorrowerInstance[];
}
const BorrowerControls = ({ lending, instances }: ControlsProps): ReactElement => {
  const [pendingId, setPendingId] = useState<string>();
  const actions = useBorrowerActions(lending.id);
  const isLocked = actions.busy || actions.retry !== undefined || actions.check !== undefined;
  const selected = instances.find(({ id }) => id === pendingId);
  const openPause = (): void => actions.start({ kind: "pause", lendingId: lending.id });
  const resume = (): void => actions.start({ kind: "resume", lendingId: lending.id });
  const cancelDelete = (): void => setPendingId(undefined);
  const startDelete = (): void => {
    if (selected !== undefined && lending.status === "terminated") {
      actions.start({ instanceId: selected.id, kind: "delete" });
      cancelDelete();
    }
  };
  const rows = instances.map(({ id, name, power }) => ({
    canDelete: lending.status === "terminated",
    id,
    name,
    power: powerStatus[power],
  }));
  return (
    <Stack>
      {redirectFailure(actions.failure)}
      <Row>
        {lending.status === "active" && (
          <Button disabled={isLocked} onClick={openPause} variant="secondary">
            {pauseText}
          </Button>
        )}
        {lending.status === "paused" && (
          <Button disabled={isLocked} onClick={resume} variant="secondary">
            {resumeText}
          </Button>
        )}
        {(lending.status === "active" || lending.status === "paused") && (
          <ButtonLink
            to={`/lender/borrowers/${encodeURIComponent(lending.id)}/end`}
            variant="secondary"
          >
            {endText}
          </ButtonLink>
        )}
      </Row>
      {actions.message !== undefined && <Notice title={actions.message} tone="note" />}
      {actions.retry !== undefined && (
        <Button disabled={actions.busy} onClick={actions.retry} variant="secondary">
          {retryText}
        </Button>
      )}
      {actions.check !== undefined && (
        <Button onClick={actions.check} variant="secondary">
          {checkText}
        </Button>
      )}
      <BorrowerInstancesPresentational busy={isLocked} onDelete={setPendingId} rows={rows} />
      {selected !== undefined && lending.status === "terminated" && (
        <ConfirmPanel
          confirmLabel="ディスクを削除"
          facts={[
            {
              detail: diskDeletion(selected),
              lost: true,
              term: "消えるもの",
            },
            { detail: "借り手の登録・処理履歴", term: "残るもの" },
          ]}
          onCancel={cancelDelete}
          onConfirm={startDelete}
          title="ディスクを削除しますか？"
        />
      )}
    </Stack>
  );
};

const BorrowerInstanceControls = ({
  lending,
}: {
  readonly lending: BorrowerLending;
}): ReactElement => {
  const { lenderBorrowers } = useApiUseCases();
  const query = useQuery({
    queryFn: async () => unwrapApiResult(await lenderBorrowers.instances(lending.id)),
    queryKey: instancesKey(lending.id),
  });
  if (query.error !== null) {
    return (
      <ApiReadFeedback
        error={query.error}
        onRetry={query.refetch}
        title="VM を取得できませんでした。"
      />
    );
  }
  if (query.data === undefined) {
    return <Notice title="VM を読み込み中" tone="note" />;
  }
  return <BorrowerControls instances={query.data} lending={lending} />;
};

const BorrowerDetailsContainer = ({ id }: { readonly id: string }): ReactElement => {
  const { lenderBorrowers } = useApiUseCases();
  const query = useQuery({
    queryFn: async () => unwrapApiResult(await lenderBorrowers.get(id)),
    queryKey: detailKey(id),
  });
  if (query.error !== null) {
    return (
      <ApiReadFeedback
        error={query.error}
        onRetry={query.refetch}
        title="貸出を取得できませんでした。"
      />
    );
  }
  if (query.data === undefined) {
    return <Notice title="貸出を読み込み中" tone="note" />;
  }
  const lending = query.data;
  return (
    <Stack>
      {(lending.status === "active" || lending.status === "paused") && (
        <BorrowerTermsContainer lending={lending} />
      )}
      <BorrowerInstanceControls lending={lending} />
    </Stack>
  );
};

export { BorrowerDetailsContainer };
